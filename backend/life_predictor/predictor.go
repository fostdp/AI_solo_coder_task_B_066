package life_predictor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

type LifePredictor struct {
	db       *sql.DB
	cfg      Config
	outCh    chan []EquipmentLifePrediction
	weibullCh chan weibullRequest
}

func NewLifePredictor(db *sql.DB, cfg Config) *LifePredictor {
	return &LifePredictor{
		db:        db,
		cfg:       cfg,
		outCh:     make(chan []EquipmentLifePrediction, 8),
		weibullCh: make(chan weibullRequest, 32),
	}
}

func (p *LifePredictor) Output() <-chan []EquipmentLifePrediction {
	return p.outCh
}

func (p *LifePredictor) Run(ctx context.Context) {
	p.startWeibullWorker(ctx)

	ticker := time.NewTicker(time.Duration(p.cfg.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			predictions, err := p.predict()
			if err != nil {
				log.Printf("life prediction error: %v", err)
				continue
			}
			if len(predictions) > 0 {
				select {
				case p.outCh <- predictions:
				default:
					log.Printf("life prediction output channel full, dropping predictions")
				}
			}
		}
	}
}

func (p *LifePredictor) predict() ([]EquipmentLifePrediction, error) {
	if p.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	rows, err := p.db.Query(`SELECT id, device_code, device_name FROM devices WHERE device_type = 'chiller'`)
	if err != nil {
		return nil, fmt.Errorf("query chiller devices: %w", err)
	}
	defer rows.Close()

	type chillerDevice struct {
		id         int
		deviceCode string
		deviceName string
	}

	var chillers []chillerDevice
	for rows.Next() {
		var c chillerDevice
		if err := rows.Scan(&c.id, &c.deviceCode, &c.deviceName); err != nil {
			return nil, fmt.Errorf("scan chiller device: %w", err)
		}
		chillers = append(chillers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("chiller rows error: %w", err)
	}

	var overhaulPredictions []EquipmentLifePrediction

	for _, ch := range chillers {
		var cumulativeRunHours float64
		var startStopCycles int
		var lastVibration float64

		err := p.db.QueryRow(`SELECT cumulative_run_hours, start_stop_cycles, last_vibration FROM equipment_runtime_stats WHERE device_id = $1`, ch.id).Scan(&cumulativeRunHours, &startStopCycles, &lastVibration)
		if err != nil {
			if err == sql.ErrNoRows {
				cumulativeRunHours = 0
				startStopCycles = 0
				lastVibration = p.cfg.VibrationBaseline

				_, insertErr := p.db.Exec(`INSERT INTO equipment_runtime_stats (device_id, cumulative_run_hours, start_stop_cycles, last_vibration, last_updated) VALUES ($1, $2, $3, $4, NOW())`,
					ch.id, cumulativeRunHours, startStopCycles, lastVibration)
				if insertErr != nil {
					log.Printf("insert runtime stats for device %d: %v", ch.id, insertErr)
					continue
				}
			} else {
				log.Printf("query runtime stats for device %d: %v", ch.id, err)
				continue
			}
		}

		var status int
		err = p.db.QueryRow(`SELECT status FROM device_telemetry WHERE device_id = $1 ORDER BY time DESC LIMIT 1`, ch.id).Scan(&status)
		if err != nil && err != sql.ErrNoRows {
			log.Printf("query telemetry status for device %d: %v", ch.id, err)
		}

		if status == 1 {
			elapsedHours := float64(p.cfg.CheckIntervalSeconds) / 3600.0
			_, updateErr := p.db.Exec(`UPDATE equipment_runtime_stats SET cumulative_run_hours = cumulative_run_hours + $1, last_updated = NOW() WHERE device_id = $2`, elapsedHours, ch.id)
			if updateErr != nil {
				log.Printf("update runtime hours for device %d: %v", ch.id, updateErr)
			} else {
				cumulativeRunHours += elapsedHours
			}
		}

		k := p.cfg.DefaultShape
		scale := p.cfg.DefaultScale
		vibrationWeight := p.cfg.VibrationWeight
		baseline := p.cfg.VibrationBaseline

		vibrationExcess := lastVibration - baseline
		if vibrationExcess < 0 {
			vibrationExcess = 0
		}
		scaleAdj := scale * (1 - vibrationWeight*(vibrationExcess/baseline))

		dataPointCount := getDeviceDataPointCount(p.db, ch.id)
		fleetAvgShape, fleetAvgScale := getFleetAvgWeibullParams(p.db)

		var priorWeight float64
		if dataPointCount < p.cfg.MinDataPoints {
			priorWeight = p.cfg.PriorWeight
		} else {
			priorWeight = p.cfg.PriorWeight * float64(p.cfg.MinDataPoints) / float64(dataPointCount)
		}

		effectiveShape := k
		effectiveScale := scaleAdj
		if fleetAvgShape > 0 && fleetAvgScale > 0 {
			effectiveShape = (1-priorWeight)*k + priorWeight*fleetAvgShape
			effectiveScale = (1-priorWeight)*scaleAdj + priorWeight*fleetAvgScale
		} else if p.cfg.PriorShape > 0 && p.cfg.PriorScale > 0 {
			effectiveShape = (1-priorWeight)*k + priorWeight*p.cfg.PriorShape
			effectiveScale = (1-priorWeight)*scaleAdj + priorWeight*p.cfg.PriorScale
		}

		failureProbability := p.computeWeibullCDF(cumulativeRunHours, effectiveShape, effectiveScale)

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

		confidenceLevel := float64(minInt(dataPointCount, p.cfg.MinDataPoints)) / float64(p.cfg.MinDataPoints)
		needsOverhaul := remainingLifePct < p.cfg.OverhaulThreshold

		var predictionID int
		var predictionTime time.Time
		err = p.db.QueryRow(`INSERT INTO equipment_life_predictions (time, device_id, cumulative_run_hours, start_stop_cycles, vibration_trend, weibull_shape, weibull_scale, failure_probability, remaining_life_pct, estimated_remaining_hours, needs_overhaul, work_order_generated, data_point_count, confidence_level, prior_weight) VALUES (NOW(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id, time`,
			ch.id, cumulativeRunHours, startStopCycles, lastVibration, effectiveShape, effectiveScale, failureProbability, remainingLifePct, estimatedRemainingHours, needsOverhaul, false, dataPointCount, confidenceLevel, priorWeight).Scan(&predictionID, &predictionTime)
		if err != nil {
			log.Printf("insert life prediction for device %d: %v", ch.id, err)
			continue
		}

		prediction := EquipmentLifePrediction{
			ID:                  predictionID,
			Time:                predictionTime,
			DeviceID:            ch.id,
			CumulativeRunHours:  cumulativeRunHours,
			StartStopCycles:     startStopCycles,
			VibrationTrend:      lastVibration,
			WeibullShape:        effectiveShape,
			WeibullScale:        effectiveScale,
			FailureProbability:  failureProbability,
			RemainingLifePct:    remainingLifePct,
			EstimatedRemainingH: estimatedRemainingHours,
			NeedsOverhaul:       needsOverhaul,
			WorkOrderGenerated:  false,
			DataPointCount:      dataPointCount,
			ConfidenceLevel:     confidenceLevel,
			PriorWeight:         priorWeight,
		}

		if needsOverhaul {
			var existingOrder bool
			err = p.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM maintenance_work_orders WHERE device_id = $1 AND status = 'pending')`, ch.id).Scan(&existingOrder)
			if err != nil {
				log.Printf("check existing work order for device %d: %v", ch.id, err)
			} else if !existingOrder {
				reason := fmt.Sprintf("Device %s (%s): remaining life %.1f%%, overhaul required", ch.deviceCode, ch.deviceName, remainingLifePct*100)
				var orderID int
				err = p.db.QueryRow(`INSERT INTO maintenance_work_orders (time, device_id, order_type, priority, reason, remaining_pct, status) VALUES (NOW(), $1, $2, $3, $4, $5, $6) RETURNING id`,
					ch.id, "overhaul", "high", reason, remainingLifePct, "pending").Scan(&orderID)
				if err != nil {
					log.Printf("insert work order for device %d: %v", ch.id, err)
				} else {
					prediction.WorkOrderGenerated = true
					_, _ = p.db.Exec(`UPDATE equipment_life_predictions SET work_order_generated = true WHERE id = $1`, predictionID)
				}
			}
			overhaulPredictions = append(overhaulPredictions, prediction)
		}
	}

	return overhaulPredictions, nil
}

func getDeviceDataPointCount(database *sql.DB, deviceID int) int {
	var count int
	err := database.QueryRow(`SELECT COUNT(*) FROM equipment_life_predictions WHERE device_id = $1`, deviceID).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}

func getFleetAvgWeibullParams(database *sql.DB) (avgShape, avgScale float64) {
	err := database.QueryRow(`SELECT AVG(weibull_shape), AVG(weibull_scale) FROM equipment_life_predictions WHERE device_id IN (SELECT id FROM devices WHERE device_type = 'chiller') AND weibull_shape > 0 AND weibull_scale > 0`).Scan(&avgShape, &avgScale)
	if err != nil || avgShape != avgShape || avgScale != avgScale {
		return 0, 0
	}
	return avgShape, avgScale
}
