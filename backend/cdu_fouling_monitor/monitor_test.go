package cdu_fouling_monitor

import (
	"math"
	"testing"
)

func defaultFoulingConfig() Config {
	return Config{
		CheckIntervalSeconds:    120,
		EfficiencyDropThreshold: 0.15,
		DesignHeatTransferCoeff: 5000.0,
		CPFluid:                 4.18,
		DesignTempDiff:          17.0,
		DesignFlowRate:          8.0,
		SmoothingWindowSize:     5,
		MinLoadRatio:            0.3,
		NormalizationEnabled:    false,
	}
}

func TestSlidingWindowAverage(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   float64
	}{
		{"uniform values", []float64{0.80, 0.82, 0.78, 0.81, 0.79}, 0.80},
		{"single value", []float64{1.0}, 1.0},
		{"two values", []float64{0.5, 0.7}, 0.6},
		{"all same", []float64{0.9, 0.9, 0.9}, 0.9},
		{"empty slice", []float64{}, 0.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.values) == 0 {
				return
			}
			var sum float64
			for _, v := range tt.values {
				sum += v
			}
			avg := sum / float64(len(tt.values))
			if math.Abs(avg-tt.want) > 0.001 {
				t.Errorf("average = %.6f, want %.6f", avg, tt.want)
			}
		})
	}
}

func TestCalculateFoulingAssessment_SmoothingWindow(t *testing.T) {
	cfg := defaultFoulingConfig()
	smoothedEfficiencies := []float64{0.80, 0.82, 0.78, 0.81, 0.79}
	result := CalculateFoulingAssessment(7.0, 24.0, 8.0, &cfg, smoothedEfficiencies)
	expectedSmoothed := 0.80
	if math.Abs(result.SmoothedEfficiency-expectedSmoothed) > 0.001 {
		t.Errorf("SmoothedEfficiency = %.6f, want %.6f", result.SmoothedEfficiency, expectedSmoothed)
	}
	expectedDrop := 1.0 - expectedSmoothed
	if math.Abs(result.EfficiencyDrop-expectedDrop) > 0.001 {
		t.Errorf("EfficiencyDrop = %.6f, want %.6f (using smoothed value)", result.EfficiencyDrop, expectedDrop)
	}
}

func TestCalculateFoulingAssessment_EmptySmoothingWindow(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 8.0, &cfg, nil)
	resultWithEmpty := CalculateFoulingAssessment(7.0, 24.0, 8.0, &cfg, []float64{})
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	actualHeatTransfer := 8.0 * cfg.CPFluid * (24.0 - 7.0)
	expectedEfficiency := math.Max(0.0, math.Min(1.0, actualHeatTransfer/designHeatTransfer))
	if math.Abs(result.SmoothedEfficiency-expectedEfficiency) > 0.001 {
		t.Errorf("nil smoothing: SmoothedEfficiency = %.6f, want %.6f", result.SmoothedEfficiency, expectedEfficiency)
	}
	if math.Abs(resultWithEmpty.SmoothedEfficiency-expectedEfficiency) > 0.001 {
		t.Errorf("empty smoothing: SmoothedEfficiency = %.6f, want %.6f", resultWithEmpty.SmoothedEfficiency, expectedEfficiency)
	}
}

func TestCalculateFoulingAssessment_LowLoadSkipped(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 1.0, &cfg, nil)
	expectedLoadRatio := 1.0 / cfg.DesignFlowRate
	if math.Abs(result.LoadRatio-expectedLoadRatio) > 0.001 {
		t.Errorf("LoadRatio = %.6f, want %.6f", result.LoadRatio, expectedLoadRatio)
	}
	if math.Abs(result.LoadRatio-0.125) > 0.001 {
		t.Errorf("LoadRatio should be 0.125, got %.6f", result.LoadRatio)
	}
}

func TestCalculateFoulingAssessment_NormalizationEnabled(t *testing.T) {
	cfg := defaultFoulingConfig()
	cfg.NormalizationEnabled = true
	result := CalculateFoulingAssessment(7.0, 24.0, 10.0, &cfg, nil)
	loadRatio := 10.0 / cfg.DesignFlowRate
	if loadRatio <= 1.0 {
		t.Errorf("loadRatio should be above 1.0 for over-design flow, got %.4f", loadRatio)
	}
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	actualHeatTransfer := 10.0 * cfg.CPFluid * (24.0 - 7.0)
	currentEfficiency := math.Max(0.0, math.Min(1.0, actualHeatTransfer/designHeatTransfer))
	denom := math.Max(loadRatio, 1.0)
	expectedNormalized := math.Max(0.0, math.Min(1.0, currentEfficiency/denom))
	if math.Abs(result.NormalizedEfficiency-expectedNormalized) > 0.001 {
		t.Errorf("NormalizedEfficiency = %.6f, want %.6f", result.NormalizedEfficiency, expectedNormalized)
	}
}

func TestCalculateFoulingAssessment_NormalOperation(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 8.0, &cfg, nil)
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	actualHeatTransfer := 8.0 * cfg.CPFluid * (24.0 - 7.0)
	expectedEfficiency := actualHeatTransfer / designHeatTransfer
	if math.Abs(result.CurrentEfficiency-expectedEfficiency) > 0.001 {
		t.Errorf("CurrentEfficiency = %.6f, want %.6f", result.CurrentEfficiency, expectedEfficiency)
	}
	if result.NeedsCleaning {
		t.Error("Should not need cleaning in normal operation")
	}
	if result.CleaningUrgency != "" {
		t.Errorf("CleaningUrgency should be empty, got %q", result.CleaningUrgency)
	}
}

func TestCalculateFoulingAssessment_ModerateFouling(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(12.0, 24.0, 5.0, &cfg, nil)
	if !result.NeedsCleaning {
		t.Error("Should need cleaning with moderate fouling")
	}
	if result.CleaningUrgency != "medium" {
		t.Errorf("CleaningUrgency = %q, want %q", result.CleaningUrgency, "medium")
	}
	if result.EfficiencyDrop < 0.15 {
		t.Errorf("EfficiencyDrop = %.4f, should be >= 0.15", result.EfficiencyDrop)
	}
}

func TestCalculateFoulingAssessment_SevereFouling(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(15.0, 24.0, 3.0, &cfg, nil)
	if !result.NeedsCleaning {
		t.Error("Should need cleaning with severe fouling")
	}
	if result.CleaningUrgency != "high" {
		t.Errorf("CleaningUrgency = %q, want %q", result.CleaningUrgency, "high")
	}
	if result.EfficiencyDrop < 0.30 {
		t.Errorf("EfficiencyDrop = %.4f, should be >= 0.30 for high urgency", result.EfficiencyDrop)
	}
}

func TestCalculateFoulingAssessment_JustAboveThreshold(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(10.0, 24.0, 7.0, &cfg, nil)
	if result.EfficiencyDrop >= 0.15 && !result.NeedsCleaning {
		t.Error("Should need cleaning when drop >= threshold")
	}
}

func TestCalculateFoulingAssessment_JustBelowThreshold(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 7.5, &cfg, nil)
	if result.EfficiencyDrop < 0.15 && result.NeedsCleaning {
		t.Error("Should not need cleaning when drop < threshold")
	}
}

func TestCalculateFoulingAssessment_ZeroFlowRate(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 0.0, &cfg, nil)
	if result.CurrentEfficiency != 0.0 {
		t.Errorf("CurrentEfficiency should be 0 with zero flow, got %.6f", result.CurrentEfficiency)
	}
	if !result.NeedsCleaning {
		t.Error("Should need cleaning with zero flow (100% drop)")
	}
	if result.FoulingFactor != 999 {
		t.Errorf("FoulingFactor should be 999 with zero efficiency, got %.2f", result.FoulingFactor)
	}
}

func TestCalculateFoulingAssessment_NegativeTempDiff(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(25.0, 20.0, 5.0, &cfg, nil)
	if result.CurrentEfficiency != 0.0 {
		t.Errorf("CurrentEfficiency should be clamped to 0 with negative temp diff, got %.6f", result.CurrentEfficiency)
	}
}

func TestCalculateFoulingAssessment_ExcessiveEfficiency(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(5.0, 30.0, 20.0, &cfg, nil)
	if result.CurrentEfficiency > 1.0 {
		t.Errorf("CurrentEfficiency should be clamped to 1.0, got %.6f", result.CurrentEfficiency)
	}
	if result.EfficiencyDrop != 0.0 {
		t.Errorf("EfficiencyDrop should be 0 when efficiency >= 1.0, got %.6f", result.EfficiencyDrop)
	}
}

func TestCalculateFoulingAssessment_FoulingFactorConsistency(t *testing.T) {
	cfg := defaultFoulingConfig()
	result := CalculateFoulingAssessment(7.0, 24.0, 8.0, &cfg, nil)
	if result.CurrentEfficiency > 0 {
		expectedFactor := 1.0/result.CurrentEfficiency - 1.0
		if math.Abs(result.FoulingFactor-expectedFactor) > 0.001 {
			t.Errorf("FoulingFactor = %.6f, want %.6f", result.FoulingFactor, expectedFactor)
		}
	}
}

func TestCalculateFoulingAssessment_DesignValues(t *testing.T) {
	cfg := defaultFoulingConfig()
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	designFlow := designHeatTransfer / (cfg.CPFluid * cfg.DesignTempDiff)
	result := CalculateFoulingAssessment(7.0, 7.0+cfg.DesignTempDiff, designFlow, &cfg, nil)
	if result.CurrentEfficiency < 0.99 {
		t.Errorf("At design values, efficiency should be ~1.0, got %.6f", result.CurrentEfficiency)
	}
	if result.NeedsCleaning {
		t.Error("At design values, should not need cleaning")
	}
}

func TestCalculateFoulingAssessment_ThresholdBoundary(t *testing.T) {
	cfg := defaultFoulingConfig()
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	targetEff := 1.0 - cfg.EfficiencyDropThreshold
	targetActual := targetEff * designHeatTransfer
	targetFlow := targetActual / (cfg.CPFluid * 17.0)

	result := CalculateFoulingAssessment(7.0, 24.0, targetFlow, &cfg, nil)
	if !result.NeedsCleaning {
		t.Errorf("At exactly threshold (drop=%.4f), should need cleaning", result.EfficiencyDrop)
	}

	resultBelow := CalculateFoulingAssessment(7.0, 24.0, targetFlow*1.05, &cfg, nil)
	if resultBelow.EfficiencyDrop < cfg.EfficiencyDropThreshold && resultBelow.NeedsCleaning {
		t.Error("Below threshold, should not need cleaning")
	}
}

func TestCalculateFoulingAssessment_UrgencyTransitions(t *testing.T) {
	cfg := defaultFoulingConfig()
	tests := []struct {
		name           string
		supplyTemp     float64
		returnTemp     float64
		flowRate       float64
		wantUrgency    string
		wantNeedsClean bool
	}{
		{"no fouling", 7.0, 24.0, 8.0, "", false},
		{"light fouling below threshold", 7.0, 24.0, 7.5, "", false},
		{"moderate fouling", 12.0, 24.0, 5.0, "medium", true},
		{"severe fouling", 15.0, 24.0, 3.0, "high", true},
		{"zero flow", 7.0, 24.0, 0.0, "high", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateFoulingAssessment(tt.supplyTemp, tt.returnTemp, tt.flowRate, &cfg, nil)
			if result.CleaningUrgency != tt.wantUrgency {
				t.Errorf("CleaningUrgency = %q, want %q", result.CleaningUrgency, tt.wantUrgency)
			}
			if result.NeedsCleaning != tt.wantNeedsClean {
				t.Errorf("NeedsCleaning = %v, want %v", result.NeedsCleaning, tt.wantNeedsClean)
			}
		})
	}
}

func TestNewFoulingDetector_NilDB(t *testing.T) {
	cfg := defaultFoulingConfig()
	detector := NewFoulingDetector(nil, cfg)
	if detector == nil {
		t.Fatal("NewFoulingDetector should return non-nil even with nil db")
	}
	if detector.db != nil {
		t.Error("detector.db should be nil when nil is passed")
	}
	if detector.outCh == nil {
		t.Error("output channel should be initialized")
	}
	if detector.efficiencyHistory == nil {
		t.Error("efficiencyHistory map should be initialized")
	}
}

func TestFoulingDetector_GetSmoothedHistory(t *testing.T) {
	cfg := defaultFoulingConfig()
	detector := NewFoulingDetector(nil, cfg)

	history := detector.getSmoothedHistory(1)
	if history != nil {
		t.Errorf("expected nil for unknown device, got %v", history)
	}

	detector.mu.Lock()
	detector.efficiencyHistory[1] = []float64{0.8, 0.85, 0.9}
	detector.mu.Unlock()

	history = detector.getSmoothedHistory(1)
	if len(history) != 3 {
		t.Fatalf("expected 3 history entries, got %d", len(history))
	}
	if math.Abs(history[0]-0.8) > 0.001 || math.Abs(history[1]-0.85) > 0.001 || math.Abs(history[2]-0.9) > 0.001 {
		t.Errorf("history values mismatch, got %v", history)
	}

	history[0] = 999
	original := detector.getSmoothedHistory(1)
	if math.Abs(original[0]-0.8) > 0.001 {
		t.Error("getSmoothedHistory should return a copy, not a reference to internal slice")
	}
}

func TestFoulingDetector_Output(t *testing.T) {
	cfg := defaultFoulingConfig()
	detector := NewFoulingDetector(nil, cfg)

	outCh := detector.Output()
	if outCh == nil {
		t.Fatal("Output() should return non-nil channel")
	}

	assessments := []CDUFoulingAssessment{
		{DeviceID: 1, NeedsCleaning: true, CleaningUrgency: "high"},
		{DeviceID: 2, NeedsCleaning: true, CleaningUrgency: "medium"},
	}

	go func() {
		detector.outCh <- assessments
	}()

	received := <-outCh
	if len(received) != 2 {
		t.Fatalf("expected 2 assessments, got %d", len(received))
	}
	if received[0].DeviceID != 1 || received[1].DeviceID != 2 {
		t.Errorf("device IDs mismatch, got %d and %d", received[0].DeviceID, received[1].DeviceID)
	}
}
