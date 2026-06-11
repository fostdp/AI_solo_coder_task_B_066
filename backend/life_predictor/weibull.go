package life_predictor

import (
	"context"
	"math"
)

type weibullRequest struct {
	hours      float64
	shape      float64
	scale      float64
	resultChan chan float64
}

func WeibullCDF(t, k, lambda float64) float64 {
	return 1 - math.Exp(-math.Pow(t/lambda, k))
}

func (p *LifePredictor) startWeibullWorker(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case req := <-p.weibullCh:
				result := WeibullCDF(req.hours, req.shape, req.scale)
				select {
				case req.resultChan <- result:
				default:
				}
			}
		}
	}()
}

func (p *LifePredictor) computeWeibullCDF(hours, shape, scale float64) float64 {
	req := weibullRequest{
		hours:      hours,
		shape:      shape,
		scale:      scale,
		resultChan: make(chan float64, 1),
	}
	select {
	case p.weibullCh <- req:
		select {
		case result := <-req.resultChan:
			return result
		default:
			return WeibullCDF(hours, shape, scale)
		}
	default:
		return WeibullCDF(hours, shape, scale)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func CalculateLifePrediction(cumulativeRunHours float64, startStopCycles int, vibrationTrend float64, dataPointCount int, cfg *Config) EquipmentLifePrediction {
	k := cfg.DefaultShape
	scale := cfg.DefaultScale
	vibrationWeight := cfg.VibrationWeight
	baseline := cfg.VibrationBaseline

	vibrationExcess := vibrationTrend - baseline
	if vibrationExcess < 0 {
		vibrationExcess = 0
	}
	scaleAdj := scale * (1 - vibrationWeight*(vibrationExcess/baseline))

	effectiveK := k
	effectiveScale := scaleAdj

	priorWeight := cfg.PriorWeight
	if dataPointCount >= cfg.MinDataPoints {
		priorWeight = cfg.PriorWeight * float64(cfg.MinDataPoints) / float64(dataPointCount)
	}

	if cfg.PriorShape > 0 && cfg.PriorScale > 0 {
		effectiveK = (1-priorWeight)*k + priorWeight*cfg.PriorShape
		effectiveScale = (1-priorWeight)*scaleAdj + priorWeight*cfg.PriorScale
	}

	confidenceLevel := float64(minInt(dataPointCount, cfg.MinDataPoints)) / float64(cfg.MinDataPoints)

	failureProbability := WeibullCDF(cumulativeRunHours, effectiveK, effectiveScale)

	remainingLifePct := 1.0 - failureProbability
	if remainingLifePct < 0 {
		remainingLifePct = 0
	}
	if remainingLifePct > 1 {
		remainingLifePct = 1
	}

	estimatedRemainingHours := effectiveScale - cumulativeRunHours
	if estimatedRemainingHours < 0 {
		estimatedRemainingHours = 0
	}

	needsOverhaul := remainingLifePct < cfg.OverhaulThreshold

	return EquipmentLifePrediction{
		CumulativeRunHours:  cumulativeRunHours,
		StartStopCycles:     startStopCycles,
		VibrationTrend:      vibrationTrend,
		WeibullShape:        effectiveK,
		WeibullScale:        effectiveScale,
		FailureProbability:  failureProbability,
		RemainingLifePct:    remainingLifePct,
		EstimatedRemainingH: estimatedRemainingHours,
		NeedsOverhaul:       needsOverhaul,
		DataPointCount:      dataPointCount,
		ConfidenceLevel:     confidenceLevel,
		PriorWeight:         priorWeight,
	}
}
