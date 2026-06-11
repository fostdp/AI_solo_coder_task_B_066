package life_predictor

import (
	"context"
	"math"
	"testing"
	"time"
)

func defaultTestConfig() *Config {
	return &Config{
		CheckIntervalSeconds: 300,
		DefaultShape:         2.5,
		DefaultScale:         60000.0,
		OverhaulThreshold:    0.20,
		VibrationBaseline:    2.0,
		VibrationWeight:      0.15,
		PriorShape:           0,
		PriorScale:           0,
		PriorWeight:          0,
		MinDataPoints:        10,
	}
}

func TestWeibullCDF_ZeroHours(t *testing.T) {
	result := WeibullCDF(0, 2.5, 60000)
	if result != 0.0 {
		t.Errorf("WeibullCDF(0) = %.6f, want 0.0", result)
	}
}

func TestWeibullCDF_AtScale(t *testing.T) {
	result := WeibullCDF(60000, 2.5, 60000)
	expected := 1 - math.Exp(-1)
	if math.Abs(result-expected) > 0.0001 {
		t.Errorf("WeibullCDF(scale) = %.6f, want %.6f", result, expected)
	}
}

func TestWeibullCDF_BeyondScale(t *testing.T) {
	result := WeibullCDF(120000, 2.5, 60000)
	if result <= 0.6321 {
		t.Errorf("WeibullCDF at 2x scale should be > 0.6321, got %.6f", result)
	}
}

func TestWeibullCDF_SmallValue(t *testing.T) {
	result := WeibullCDF(1000, 2.5, 60000)
	if result > 0.001 {
		t.Errorf("WeibullCDF at early hours should be very small, got %.6f", result)
	}
}

func TestWeibullCDF_Monotonicity(t *testing.T) {
	prev := 0.0
	for h := 0.0; h < 120000; h += 10000 {
		curr := WeibullCDF(h, 2.5, 60000)
		if curr < prev {
			t.Errorf("WeibullCDF should be monotonically increasing: at h=%.0f, CDF=%.6f < prev=%.6f", h, curr, prev)
		}
		prev = curr
	}
}

func TestWeibullCDF_RangeZeroToOne(t *testing.T) {
	for h := 0.0; h < 200000; h += 5000 {
		result := WeibullCDF(h, 2.5, 60000)
		if result < 0 || result > 1 {
			t.Errorf("WeibullCDF(%.0f) = %.6f, out of [0,1] range", h, result)
		}
	}
}

func TestCalculateLifePrediction_NewEquipment(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(1000, 50, 2.0, 0, cfg)
	if result.NeedsOverhaul {
		t.Error("New equipment should not need overhaul")
	}
	if result.RemainingLifePct < 0.95 {
		t.Errorf("New equipment remaining life should be > 95%%, got %.2f%%", result.RemainingLifePct*100)
	}
	if result.FailureProbability > 0.05 {
		t.Errorf("New equipment failure probability should be very low, got %.6f", result.FailureProbability)
	}
}

func TestCalculateLifePrediction_AgedEquipment(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(75000, 1500, 2.0, 0, cfg)
	if !result.NeedsOverhaul {
		t.Error("Aged equipment should need overhaul")
	}
	if result.RemainingLifePct >= cfg.OverhaulThreshold {
		t.Errorf("RemainingLifePct = %.4f, should be < %.4f", result.RemainingLifePct, cfg.OverhaulThreshold)
	}
}

func TestCalculateLifePrediction_HighVibration(t *testing.T) {
	cfg := defaultTestConfig()
	normalResult := CalculateLifePrediction(30000, 500, 2.0, 0, cfg)
	highVibResult := CalculateLifePrediction(30000, 500, 5.0, 0, cfg)
	if highVibResult.WeibullScale >= normalResult.WeibullScale {
		t.Error("High vibration should reduce Weibull scale")
	}
	if highVibResult.FailureProbability <= normalResult.FailureProbability {
		t.Error("High vibration should increase failure probability")
	}
	if highVibResult.RemainingLifePct >= normalResult.RemainingLifePct {
		t.Error("High vibration should decrease remaining life pct")
	}
}

func TestCalculateLifePrediction_VibrationAtBaseline(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(30000, 500, 2.0, 0, cfg)
	if result.WeibullScale != cfg.DefaultScale {
		t.Errorf("At baseline vibration, scale should equal default, got %.2f", result.WeibullScale)
	}
}

func TestCalculateLifePrediction_VibrationBelowBaseline(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(30000, 500, 1.0, 0, cfg)
	if result.WeibullScale != cfg.DefaultScale {
		t.Errorf("Below-baseline vibration should not increase scale, got %.2f", result.WeibullScale)
	}
}

func TestCalculateLifePrediction_ZeroRunHours(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(0, 0, 2.0, 0, cfg)
	if result.FailureProbability != 0 {
		t.Errorf("Zero hours should have zero failure probability, got %.6f", result.FailureProbability)
	}
	if result.RemainingLifePct != 1.0 {
		t.Errorf("Zero hours should have 100%% remaining life, got %.4f", result.RemainingLifePct)
	}
}

func TestCalculateLifePrediction_ExtremeRunHours(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateLifePrediction(200000, 5000, 2.0, 0, cfg)
	if result.RemainingLifePct > 1e-6 {
		t.Errorf("Extreme hours should clamp remaining to ~0, got %.10f", result.RemainingLifePct)
	}
	if result.EstimatedRemainingH != 0 {
		t.Errorf("Extreme hours should have 0 estimated remaining, got %.2f", result.EstimatedRemainingH)
	}
}

func TestCalculateLifePrediction_OverhaulThresholdBoundary(t *testing.T) {
	cfg := defaultTestConfig()
	hoursAtThreshold := findHoursAtRemainingPct(cfg, cfg.OverhaulThreshold)
	result := CalculateLifePrediction(hoursAtThreshold+1, 500, 2.0, 0, cfg)
	if !result.NeedsOverhaul {
		t.Error("Just above threshold hours should trigger overhaul")
	}
	resultBelow := CalculateLifePrediction(hoursAtThreshold-1, 500, 2.0, 0, cfg)
	if resultBelow.NeedsOverhaul {
		t.Error("Just below threshold hours should not trigger overhaul")
	}
}

func findHoursAtRemainingPct(cfg *Config, targetPct float64) float64 {
	lo, hi := 0.0, cfg.DefaultScale*2.0
	for i := 0; i < 100; i++ {
		mid := (lo + hi) / 2
		pred := CalculateLifePrediction(mid, 0, cfg.VibrationBaseline, 0, cfg)
		if pred.RemainingLifePct < targetPct {
			hi = mid
		} else {
			lo = mid
		}
	}
	return (lo + hi) / 2
}

func TestCalculateLifePrediction_ScaleAdjustment(t *testing.T) {
	cfg := defaultTestConfig()
	tests := []struct {
		vibration float64
		wantScale float64
	}{
		{1.0, cfg.DefaultScale},
		{2.0, cfg.DefaultScale},
		{4.0, cfg.DefaultScale * (1 - cfg.VibrationWeight*((4.0-cfg.VibrationBaseline)/cfg.VibrationBaseline))},
		{6.0, cfg.DefaultScale * (1 - cfg.VibrationWeight*((6.0-cfg.VibrationBaseline)/cfg.VibrationBaseline))},
	}
	for _, tt := range tests {
		result := CalculateLifePrediction(10000, 100, tt.vibration, 0, cfg)
		if math.Abs(result.WeibullScale-tt.wantScale) > 0.01 {
			t.Errorf("vibration=%.1f: WeibullScale = %.2f, want %.2f", tt.vibration, result.WeibullScale, tt.wantScale)
		}
	}
}

func TestCalculateLifePrediction_RemainingLifeClamped(t *testing.T) {
	cfg := defaultTestConfig()
	for _, hours := range []float64{0, 1000, 30000, 60000, 120000, 200000} {
		result := CalculateLifePrediction(hours, 100, 2.0, 0, cfg)
		if result.RemainingLifePct < 0 || result.RemainingLifePct > 1 {
			t.Errorf("hours=%.0f: RemainingLifePct=%.6f out of [0,1]", hours, result.RemainingLifePct)
		}
	}
}

func TestCalculateLifePrediction_BayesianWithFewDataPoints(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.PriorShape = 2.0
	cfg.PriorScale = 55000.0
	cfg.PriorWeight = 0.5
	result := CalculateLifePrediction(10000, 100, 2.0, 2, cfg)
	expectedPriorWeight := 0.5
	if math.Abs(result.PriorWeight-expectedPriorWeight) > 0.001 {
		t.Errorf("PriorWeight = %.6f, want %.6f", result.PriorWeight, expectedPriorWeight)
	}
	expectedShape := (1-expectedPriorWeight)*2.5 + expectedPriorWeight*2.0
	expectedScale := (1-expectedPriorWeight)*60000.0 + expectedPriorWeight*55000.0
	if math.Abs(result.WeibullShape-expectedShape) > 0.01 {
		t.Errorf("WeibullShape = %.6f, want %.6f (blended toward prior)", result.WeibullShape, expectedShape)
	}
	if math.Abs(result.WeibullScale-expectedScale) > 0.01 {
		t.Errorf("WeibullScale = %.6f, want %.6f (blended toward prior)", result.WeibullScale, expectedScale)
	}
	expectedConfidence := 2.0 / 10.0
	if math.Abs(result.ConfidenceLevel-expectedConfidence) > 0.001 {
		t.Errorf("ConfidenceLevel = %.6f, want %.6f", result.ConfidenceLevel, expectedConfidence)
	}
}

func TestCalculateLifePrediction_BayesianWithSufficientData(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.PriorShape = 2.0
	cfg.PriorScale = 55000.0
	cfg.PriorWeight = 0.5
	result := CalculateLifePrediction(10000, 100, 2.0, 100, cfg)
	if result.PriorWeight > 0.1 {
		t.Errorf("PriorWeight should shrink to near 0 with 100 data points, got %.6f", result.PriorWeight)
	}
	if math.Abs(result.WeibullShape-2.5) > 0.1 {
		t.Errorf("WeibullShape should be close to raw value 2.5, got %.6f", result.WeibullShape)
	}
	if math.Abs(result.WeibullScale-60000.0) > 300.0 {
		t.Errorf("WeibullScale should be close to raw value 60000.0, got %.6f", result.WeibullScale)
	}
}

func TestCalculateLifePrediction_BayesianNoPrior(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.PriorShape = 0
	cfg.PriorScale = 0
	cfg.PriorWeight = 0.5
	result := CalculateLifePrediction(10000, 100, 2.0, 5, cfg)
	if math.Abs(result.WeibullShape-2.5) > 0.001 {
		t.Errorf("With no prior, WeibullShape should equal raw value 2.5, got %.6f", result.WeibullShape)
	}
	if math.Abs(result.WeibullScale-60000.0) > 0.01 {
		t.Errorf("With no prior, WeibullScale should equal raw value 60000.0, got %.6f", result.WeibullScale)
	}
}

func TestCalculateLifePrediction_ConfidenceLevel(t *testing.T) {
	cfg := defaultTestConfig()
	tests := []struct {
		name           string
		dataPointCount int
		wantConfidence float64
	}{
		{"0 points", 0, 0.0},
		{"5 points", 5, 0.5},
		{"10 points", 10, 1.0},
		{"20 points", 20, 1.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateLifePrediction(10000, 100, 2.0, tt.dataPointCount, cfg)
			if math.Abs(result.ConfidenceLevel-tt.wantConfidence) > 0.001 {
				t.Errorf("ConfidenceLevel = %.6f, want %.6f", result.ConfidenceLevel, tt.wantConfidence)
			}
		})
	}
}

func TestCalculateLifePrediction_PriorWeightDecay(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.PriorShape = 2.0
	cfg.PriorScale = 55000.0
	cfg.PriorWeight = 0.5
	result5 := CalculateLifePrediction(10000, 100, 2.0, 5, cfg)
	result20 := CalculateLifePrediction(10000, 100, 2.0, 20, cfg)
	result50 := CalculateLifePrediction(10000, 100, 2.0, 50, cfg)
	if result20.PriorWeight >= result5.PriorWeight {
		t.Errorf("PriorWeight should decrease with more data: 20pts=%.6f vs 5pts=%.6f", result20.PriorWeight, result5.PriorWeight)
	}
	if result50.PriorWeight >= result20.PriorWeight {
		t.Errorf("PriorWeight should decrease with more data: 50pts=%.6f vs 20pts=%.6f", result50.PriorWeight, result20.PriorWeight)
	}
}

func TestWeibullWorker(t *testing.T) {
	cfg := Config{
		CheckIntervalSeconds: 300,
		DefaultShape:         2.5,
		DefaultScale:         60000.0,
		VibrationBaseline:    2.0,
		MinDataPoints:        10,
	}
	p := NewLifePredictor(nil, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.startWeibullWorker(ctx)

	testCases := []struct {
		hours  float64
		shape  float64
		scale  float64
	}{
		{0, 2.5, 60000},
		{60000, 2.5, 60000},
		{1000, 2.5, 60000},
		{30000, 3.0, 50000},
	}

	for _, tc := range testCases {
		result := p.computeWeibullCDF(tc.hours, tc.shape, tc.scale)
		expected := WeibullCDF(tc.hours, tc.shape, tc.scale)
		if math.Abs(result-expected) > 1e-9 {
			t.Errorf("computeWeibullCDF(%v, %v, %v) = %.10f, want %.10f", tc.hours, tc.shape, tc.scale, result, expected)
		}
	}
}

func TestComputeWeibullCDF(t *testing.T) {
	cfg := Config{
		CheckIntervalSeconds: 300,
		DefaultShape:         2.5,
		DefaultScale:         60000.0,
		VibrationBaseline:    2.0,
		MinDataPoints:        10,
	}
	p := NewLifePredictor(nil, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.startWeibullWorker(ctx)

	testCases := []struct {
		hours float64
		shape float64
		scale float64
	}{
		{0, 2.5, 60000},
		{1000, 2.5, 60000},
		{30000, 2.5, 60000},
		{60000, 2.5, 60000},
		{120000, 2.5, 60000},
		{25000, 3.0, 50000},
		{50000, 1.5, 70000},
	}

	for _, tc := range testCases {
		workerResult := p.computeWeibullCDF(tc.hours, tc.shape, tc.scale)
		directResult := WeibullCDF(tc.hours, tc.shape, tc.scale)
		if math.Abs(workerResult-directResult) > 1e-9 {
			t.Errorf("worker result %.10f != direct WeibullCDF %.10f for (hours=%v, shape=%v, scale=%v)",
				workerResult, directResult, tc.hours, tc.shape, tc.scale)
		}
	}
}

func TestNewLifePredictor_NilDB(t *testing.T) {
	cfg := Config{
		CheckIntervalSeconds: 60,
		DefaultShape:         2.5,
		DefaultScale:         60000.0,
		VibrationBaseline:    2.0,
		MinDataPoints:        10,
	}
	p := NewLifePredictor(nil, cfg)
	if p == nil {
		t.Fatal("NewLifePredictor should not return nil")
	}
	if p.db != nil {
		t.Error("db should be nil when nil is passed")
	}
	if p.weibullCh == nil {
		t.Error("weibullCh should be initialized")
	}
	if p.outCh == nil {
		t.Error("outCh should be initialized")
	}
}

func TestLifePredictor_Output(t *testing.T) {
	cfg := Config{
		CheckIntervalSeconds: 60,
		DefaultShape:         2.5,
		DefaultScale:         60000.0,
		VibrationBaseline:    2.0,
		MinDataPoints:        10,
	}
	p := NewLifePredictor(nil, cfg)
	outCh := p.Output()
	if outCh == nil {
		t.Error("Output() should not return nil channel")
	}

	testPredictions := []EquipmentLifePrediction{
		{
			DeviceID:           1,
			CumulativeRunHours: 10000,
			RemainingLifePct:   0.95,
		},
	}

	select {
	case p.outCh <- testPredictions:
	default:
		t.Fatal("should be able to send to output channel")
	}

	select {
	case received := <-outCh:
		if len(received) != 1 {
			t.Errorf("expected 1 prediction, got %d", len(received))
		}
		if received[0].DeviceID != 1 {
			t.Errorf("expected device_id 1, got %d", received[0].DeviceID)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for output from channel")
	}
}
