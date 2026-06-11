package carbon_tracker

import (
	"math"
	"testing"
)

func defaultTestConfig() *Config {
	return &Config{
		CalculateIntervalSeconds: 300,
		EmissionFactor:           0.5810,
		DefaultEmissionFactor:    0.5810,
		AnnualQuota:              5000.0,
		CreditPricePerTon:        55.0,
		QuotaWarningThreshold:    0.80,
	}
}

func TestCalculateCarbonEmission_NormalCase(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 0.0, cfg.EmissionFactor, cfg)
	expectedRate := 1000.0 * 0.5810
	if math.Abs(result.EmissionRate-expectedRate) > 0.01 {
		t.Errorf("EmissionRate = %.4f, want %.4f", result.EmissionRate, expectedRate)
	}
	intervalHours := 300.0 / 3600.0
	expectedIncremental := expectedRate * intervalHours / 1000.0
	if math.Abs(result.CumulativeEmission-expectedIncremental) > 0.0001 {
		t.Errorf("CumulativeEmission = %.6f, want %.6f", result.CumulativeEmission, expectedIncremental)
	}
}

func TestCalculateCarbonEmission_Cumulative(t *testing.T) {
	cfg := defaultTestConfig()
	result1 := CalculateCarbonEmission(1000.0, 0.0, cfg.EmissionFactor, cfg)
	result2 := CalculateCarbonEmission(1000.0, result1.CumulativeEmission, cfg.EmissionFactor, cfg)
	expectedIncremental := 1000.0 * 0.5810 * (300.0 / 3600.0) / 1000.0
	if math.Abs(result2.CumulativeEmission-2*expectedIncremental) > 0.0001 {
		t.Errorf("Cumulative should accumulate: got %.6f, want %.6f", result2.CumulativeEmission, 2*expectedIncremental)
	}
}

func TestCalculateCarbonEmission_EmissionFactorAccuracy(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 0.0, cfg.EmissionFactor, cfg)
	if math.Abs(result.EmissionFactor-0.5810) > 0.0001 {
		t.Errorf("EmissionFactor = %.4f, want 0.5810", result.EmissionFactor)
	}
	expectedRate := 1000.0 * 0.5810
	if math.Abs(result.EmissionRate-expectedRate) > 0.01 {
		t.Errorf("EmissionRate should be power * factor = %.4f, got %.4f", expectedRate, result.EmissionRate)
	}
}

func TestCalculateCarbonEmission_CarbonIntensity(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 0.0, cfg.EmissionFactor, cfg)
	expectedIntensity := result.EmissionRate / 1000.0 * 1000
	if math.Abs(result.CarbonIntensity-expectedIntensity) > 0.01 {
		t.Errorf("CarbonIntensity = %.4f, want %.4f", result.CarbonIntensity, expectedIntensity)
	}
	if math.Abs(result.CarbonIntensity-0.5810*1000) > 0.1 {
		t.Errorf("CarbonIntensity should equal factor*1000 = 581.0, got %.4f", result.CarbonIntensity)
	}
}

func TestCalculateCarbonEmission_ZeroPower(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(0.0, 0.0, cfg.EmissionFactor, cfg)
	if result.EmissionRate != 0 {
		t.Errorf("EmissionRate should be 0 with zero power, got %.4f", result.EmissionRate)
	}
	if result.CarbonIntensity != 0 {
		t.Errorf("CarbonIntensity should be 0 with zero power, got %.4f", result.CarbonIntensity)
	}
}

func TestCalculateCarbonEmission_QuotaExceeded(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 5000.0, cfg.EmissionFactor, cfg)
	if !result.QuotaExceeded {
		t.Error("Should detect quota exceeded when cumulative > quota")
	}
	if result.QuotaRemaining >= 0 {
		t.Errorf("QuotaRemaining should be negative, got %.4f", result.QuotaRemaining)
	}
}

func TestCalculateCarbonEmission_QuotaNotExceeded(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(100.0, 0.0, cfg.EmissionFactor, cfg)
	if result.QuotaExceeded {
		t.Error("Should not detect quota exceeded with small emission")
	}
	if result.QuotaRemaining != result.CarbonQuota-result.CumulativeEmission {
		t.Errorf("QuotaRemaining mismatch")
	}
}

func TestCalculateCarbonEmission_ExactlyAtQuota(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(0.0, cfg.AnnualQuota, cfg.EmissionFactor, cfg)
	if result.QuotaExceeded {
		t.Error("Exactly at quota should not be exceeded")
	}
	if result.QuotaRemaining != 0 {
		t.Errorf("QuotaRemaining should be 0 at exactly quota, got %.4f", result.QuotaRemaining)
	}
}

func TestShouldGenerateCreditSuggestion_QuotaExceeded(t *testing.T) {
	if !ShouldGenerateCreditSuggestion(6000.0, 5000.0, 0.80) {
		t.Error("Should generate suggestion when quota exceeded")
	}
}

func TestShouldGenerateCreditSuggestion_WarningZone(t *testing.T) {
	if !ShouldGenerateCreditSuggestion(4500.0, 5000.0, 0.80) {
		t.Error("Should generate suggestion when in warning zone (remaining/quota < 0.20)")
	}
}

func TestShouldGenerateCreditSuggestion_SafeZone(t *testing.T) {
	if ShouldGenerateCreditSuggestion(1000.0, 5000.0, 0.80) {
		t.Error("Should not generate suggestion when in safe zone")
	}
}

func TestShouldGenerateCreditSuggestion_ExactlyAtWarningBoundary(t *testing.T) {
	cumulative := 5000.0 * 0.80
	if ShouldGenerateCreditSuggestion(cumulative, 5000.0, 0.80) {
		t.Error("At exactly warning boundary with strict <, should not generate suggestion")
	}
}

func TestShouldGenerateCreditSuggestion_JustBelowWarningBoundary(t *testing.T) {
	cumulative := 5000.0*0.80 - 1.0
	if ShouldGenerateCreditSuggestion(cumulative, 5000.0, 0.80) {
		t.Error("Just below warning boundary, should not generate suggestion")
	}
}

func TestCalculateCarbonEmission_VariousPowerLevels(t *testing.T) {
	cfg := defaultTestConfig()
	tests := []struct {
		name     string
		powerKW  float64
		wantRate float64
	}{
		{"500kW", 500.0, 500.0 * 0.5810},
		{"1000kW", 1000.0, 1000.0 * 0.5810},
		{"2000kW", 2000.0, 2000.0 * 0.5810},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateCarbonEmission(tt.powerKW, 0.0, cfg.EmissionFactor, cfg)
			if math.Abs(result.EmissionRate-tt.wantRate) > 0.01 {
				t.Errorf("EmissionRate = %.4f, want %.4f", result.EmissionRate, tt.wantRate)
			}
		})
	}
}

func TestCalculateCarbonEmission_IncrementalConsistency(t *testing.T) {
	cfg := defaultTestConfig()
	var cumulative float64
	for i := 0; i < 10; i++ {
		result := CalculateCarbonEmission(1000.0, cumulative, cfg.EmissionFactor, cfg)
		incremental := result.CumulativeEmission - cumulative
		expectedIncremental := 1000.0 * 0.5810 * (300.0 / 3600.0) / 1000.0
		if math.Abs(incremental-expectedIncremental) > 0.00001 {
			t.Errorf("Step %d: incremental = %.8f, want %.8f", i, incremental, expectedIncremental)
		}
		cumulative = result.CumulativeEmission
	}
}

func TestCalculateCarbonEmission_LargePowerAndCumulative(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(50000.0, 100000.0, cfg.EmissionFactor, cfg)
	if !result.QuotaExceeded {
		t.Error("Large values should exceed quota")
	}
	if result.QuotaRemaining >= 0 {
		t.Error("QuotaRemaining should be negative")
	}
}

func TestCalculateCarbonEmission_DefaultFactorFallback(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 0.0, 0.0, cfg)
	if math.Abs(result.EmissionFactor-cfg.DefaultEmissionFactor) > 0.0001 {
		t.Errorf("EmissionFactor = %.4f, want DefaultEmissionFactor %.4f", result.EmissionFactor, cfg.DefaultEmissionFactor)
	}
}

func TestCalculateCarbonEmission_ZeroFactorHardcodedFallback(t *testing.T) {
	cfg := &Config{
		CalculateIntervalSeconds: 300,
		EmissionFactor:           0,
		DefaultEmissionFactor:    0,
		AnnualQuota:              5000.0,
		CreditPricePerTon:        55.0,
		QuotaWarningThreshold:    0.80,
	}
	result := CalculateCarbonEmission(1000.0, 0.0, 0.0, cfg)
	if math.Abs(result.EmissionFactor-0.5810) > 0.0001 {
		t.Errorf("EmissionFactor = %.4f, want hardcoded fallback 0.5810", result.EmissionFactor)
	}
}

func TestCalculateCarbonEmission_NegativeFactorFallback(t *testing.T) {
	cfg := defaultTestConfig()
	result := CalculateCarbonEmission(1000.0, 0.0, -1.0, cfg)
	if math.Abs(result.EmissionFactor-cfg.DefaultEmissionFactor) > 0.0001 {
		t.Errorf("EmissionFactor = %.4f, want DefaultEmissionFactor %.4f for negative input", result.EmissionFactor, cfg.DefaultEmissionFactor)
	}
}

func TestCarbonTracker_UpdateEmissionFactor(t *testing.T) {
	cfg := Config{
		EmissionFactor: 0.5810,
	}
	tracker := NewCarbonTracker(nil, cfg, nil)

	err := tracker.UpdateEmissionFactor(0.7)
	if err != nil {
		t.Errorf("UpdateEmissionFactor returned unexpected error: %v", err)
	}
	factor := tracker.GetEffectiveFactor()
	if math.Abs(factor-0.7) > 0.0001 {
		t.Errorf("effective factor = %.4f, want 0.7", factor)
	}
}

func TestCarbonTracker_UpdateEmissionFactor_Invalid(t *testing.T) {
	cfg := Config{
		EmissionFactor: 0.5810,
	}
	tracker := NewCarbonTracker(nil, cfg, nil)

	err := tracker.UpdateEmissionFactor(0)
	if err == nil {
		t.Error("UpdateEmissionFactor(0) should return error")
	}
	err = tracker.UpdateEmissionFactor(-1.0)
	if err == nil {
		t.Error("UpdateEmissionFactor(-1.0) should return error")
	}
}

func TestCarbonTracker_GetEffectiveFactor_Fallback(t *testing.T) {
	t.Run("uses configured factor", func(t *testing.T) {
		cfg := Config{EmissionFactor: 0.5, DefaultEmissionFactor: 0.5810}
		tracker := NewCarbonTracker(nil, cfg, nil)
		f := tracker.GetEffectiveFactor()
		if math.Abs(f-0.5) > 0.0001 {
			t.Errorf("expected 0.5, got %.4f", f)
		}
	})

	t.Run("falls back to default factor", func(t *testing.T) {
		cfg := Config{EmissionFactor: 0, DefaultEmissionFactor: 0.5810}
		tracker := NewCarbonTracker(nil, cfg, nil)
		f := tracker.GetEffectiveFactor()
		if math.Abs(f-0.5810) > 0.0001 {
			t.Errorf("expected default 0.5810, got %.4f", f)
		}
	})

	t.Run("falls back to hardcoded factor", func(t *testing.T) {
		cfg := Config{EmissionFactor: 0, DefaultEmissionFactor: 0}
		tracker := NewCarbonTracker(nil, cfg, nil)
		f := tracker.GetEffectiveFactor()
		if math.Abs(f-0.5810) > 0.0001 {
			t.Errorf("expected hardcoded 0.5810, got %.4f", f)
		}
	})
}

func TestCarbonTracker_AggregatedData(t *testing.T) {
	cfg := Config{}
	tracker := NewCarbonTracker(nil, cfg, nil)

	data := tracker.GetAggregatedData()
	if data != nil {
		t.Error("initial aggregated data should be nil")
	}

	tracker.mu.Lock()
	tracker.aggregatedData = &AggregatedData{
		AvgPowerKW:       1000.0,
		TotalEmissionTon: 500.0,
		SampleCount:      42,
	}
	tracker.mu.Unlock()

	data = tracker.GetAggregatedData()
	if data == nil {
		t.Fatal("aggregated data should not be nil after set")
	}
	if math.Abs(data.AvgPowerKW-1000.0) > 0.01 {
		t.Errorf("AvgPowerKW = %.4f, want 1000.0", data.AvgPowerKW)
	}
	if data.SampleCount != 42 {
		t.Errorf("SampleCount = %d, want 42", data.SampleCount)
	}
}

func TestNewCarbonTracker_NilDB(t *testing.T) {
	cfg := Config{
		CalculateIntervalSeconds: 300,
		EmissionFactor:           0.5810,
	}
	tracker := NewCarbonTracker(nil, cfg, nil)
	if tracker == nil {
		t.Fatal("NewCarbonTracker should return non-nil even with nil db")
	}
	if tracker.db != nil {
		t.Error("db should be nil")
	}
}

func TestNewCarbonTracker_Output(t *testing.T) {
	cfg := Config{
		CalculateIntervalSeconds: 300,
		EmissionFactor:           0.5810,
	}
	tracker := NewCarbonTracker(nil, cfg, nil)

	ch := tracker.Output()
	if ch == nil {
		t.Fatal("Output() should return non-nil channel")
	}
}
