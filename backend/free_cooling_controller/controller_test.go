package free_cooling_controller

import (
	"math"
	"testing"
)

func defaultFreeCoolingConfig() Config {
	return Config{
		CheckIntervalSeconds:     60,
		WetBulbThreshold:         10.0,
		MinApproachTemp:          5.0,
		EnergySavingRatio:        0.6,
		AutoSwitchEnabled:        false,
		ModbusCommandAddress:     100,
		ModbusCommandValue:       1,
		HysteresisMargin:         2.0,
		MinSwitchIntervalSeconds: 1800,
	}
}

func TestEvaluateFreeCooling_ViableConditions(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(8.0, 20.0, 500.0, "mechanical", &cfg)
	if !result.IsFreeCoolingViable {
		t.Error("Should be viable when wet bulb <= 10 and approach >= 5")
	}
	if result.RecommendedMode != "free_cooling" {
		t.Errorf("RecommendedMode = %q, want %q", result.RecommendedMode, "free_cooling")
	}
	if math.Abs(result.EstimatedSavingKW-500.0*0.6) > 0.01 {
		t.Errorf("EstimatedSavingKW = %.2f, want %.2f", result.EstimatedSavingKW, 300.0)
	}
	if math.Abs(result.EstimatedSavingPct-60.0) > 0.01 {
		t.Errorf("EstimatedSavingPct = %.2f, want %.2f", result.EstimatedSavingPct, 60.0)
	}
}

func TestEvaluateFreeCooling_WetBulbTooHigh(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(15.0, 20.0, 500.0, "mechanical", &cfg)
	if result.IsFreeCoolingViable {
		t.Error("Should not be viable when wet bulb > threshold")
	}
	if result.RecommendedMode != "mechanical" {
		t.Errorf("RecommendedMode = %q, want %q", result.RecommendedMode, "mechanical")
	}
	if result.EstimatedSavingKW != 0 {
		t.Errorf("EstimatedSavingKW should be 0 when not viable, got %.2f", result.EstimatedSavingKW)
	}
}

func TestEvaluateFreeCooling_ApproachTempTooSmall(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(8.0, 10.0, 500.0, "mechanical", &cfg)
	if result.IsFreeCoolingViable {
		t.Error("Should not be viable when approach temp < min approach")
	}
	if result.ApproachTemp != 2.0 {
		t.Errorf("ApproachTemp = %.2f, want 2.0", result.ApproachTemp)
	}
}

func TestEvaluateFreeCooling_ExactWetBulbThreshold(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(10.0, 20.0, 500.0, "mechanical", &cfg)
	if result.IsFreeCoolingViable {
		t.Error("Should not be viable at wet bulb = threshold when in mechanical mode due to hysteresis")
	}
	resultFC := EvaluateFreeCooling(10.0, 20.0, 500.0, "free_cooling", &cfg)
	if !resultFC.IsFreeCoolingViable {
		t.Error("Should remain viable at wet bulb = threshold when in free_cooling mode due to hysteresis")
	}
}

func TestEvaluateFreeCooling_ExactApproachThreshold(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(5.0, 10.0, 500.0, "mechanical", &cfg)
	if !result.IsFreeCoolingViable {
		t.Error("Should be viable at exactly approach = min approach")
	}
}

func TestEvaluateFreeCooling_NegativeWetBulb(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(-5.0, 10.0, 500.0, "mechanical", &cfg)
	if !result.IsFreeCoolingViable {
		t.Error("Should be viable with negative wet bulb (winter)")
	}
	if result.ApproachTemp != 15.0 {
		t.Errorf("ApproachTemp = %.2f, want 15.0", result.ApproachTemp)
	}
}

func TestEvaluateFreeCooling_ZeroCoolingPower(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(5.0, 15.0, 0.0, "mechanical", &cfg)
	if !result.IsFreeCoolingViable {
		t.Error("Should be viable regardless of cooling power")
	}
	if result.EstimatedSavingKW != 0 {
		t.Errorf("EstimatedSavingKW should be 0 when cooling power is 0, got %.2f", result.EstimatedSavingKW)
	}
}

func TestEvaluateFreeCooling_HighWetBulbHighApproach(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(25.0, 50.0, 500.0, "mechanical", &cfg)
	if result.IsFreeCoolingViable {
		t.Error("Should not be viable when wet bulb > threshold regardless of approach")
	}
}

func TestEvaluateFreeCooling_SavingCalculation(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	tests := []struct {
		name          string
		coolingPower  float64
		wantSavingKW  float64
		wantSavingPct float64
	}{
		{"1000kW", 1000.0, 600.0, 60.0},
		{"500kW", 500.0, 300.0, 60.0},
		{"100kW", 100.0, 60.0, 60.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EvaluateFreeCooling(5.0, 15.0, tt.coolingPower, "mechanical", &cfg)
			if math.Abs(result.EstimatedSavingKW-tt.wantSavingKW) > 0.01 {
				t.Errorf("EstimatedSavingKW = %.2f, want %.2f", result.EstimatedSavingKW, tt.wantSavingKW)
			}
			if math.Abs(result.EstimatedSavingPct-tt.wantSavingPct) > 0.01 {
				t.Errorf("EstimatedSavingPct = %.2f, want %.2f", result.EstimatedSavingPct, tt.wantSavingPct)
			}
		})
	}
}

func TestEvaluateFreeCooling_ApproachTempCalculation(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	tests := []struct {
		wetBulb      float64
		returnTemp   float64
		wantApproach float64
	}{
		{5.0, 15.0, 10.0},
		{10.0, 10.0, 0.0},
		{-5.0, 20.0, 25.0},
		{8.0, 12.0, 4.0},
	}
	for _, tt := range tests {
		result := EvaluateFreeCooling(tt.wetBulb, tt.returnTemp, 500.0, "mechanical", &cfg)
		if math.Abs(result.ApproachTemp-tt.wantApproach) > 0.01 {
			t.Errorf("ApproachTemp = %.2f, want %.2f", result.ApproachTemp, tt.wantApproach)
		}
	}
}

func TestEvaluateFreeCooling_BothConditionsMustBeMet(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result1 := EvaluateFreeCooling(8.0, 11.0, 500.0, "mechanical", &cfg)
	if result1.IsFreeCoolingViable {
		t.Error("Approach too small, should not be viable even with good wet bulb")
	}
	result2 := EvaluateFreeCooling(12.0, 25.0, 500.0, "mechanical", &cfg)
	if result2.IsFreeCoolingViable {
		t.Error("Wet bulb too high, should not be viable even with good approach")
	}
}

func TestEvaluateFreeCooling_HysteresisMechanicalMode(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(10.0, 20.0, 500.0, "mechanical", &cfg)
	if result.IsFreeCoolingViable {
		t.Error("In mechanical mode, wetBulb=10.0 at threshold should NOT be viable (requires <= 8.0)")
	}
}

func TestEvaluateFreeCooling_HysteresisFreeCoolingMode(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result := EvaluateFreeCooling(12.0, 20.0, 500.0, "free_cooling", &cfg)
	if !result.IsFreeCoolingViable {
		t.Error("In free_cooling mode, wetBulb=12.0 (threshold+margin) should still be viable")
	}
}

func TestEvaluateFreeCooling_HysteresisPreventsOscillation(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result1 := EvaluateFreeCooling(9.5, 20.0, 500.0, "mechanical", &cfg)
	if result1.IsFreeCoolingViable {
		t.Error("Step 1: mechanical mode at wetBulb=9.5 should not be viable (need <= 8.0)")
	}
	result2 := EvaluateFreeCooling(7.0, 20.0, 500.0, "mechanical", &cfg)
	if !result2.IsFreeCoolingViable {
		t.Error("Step 2: mechanical mode at wetBulb=7.0 should be viable")
	}
	result3 := EvaluateFreeCooling(11.0, 20.0, 500.0, "free_cooling", &cfg)
	if !result3.IsFreeCoolingViable {
		t.Error("Step 3: free_cooling mode at wetBulb=11.0 should still be viable (allows up to 12.0)")
	}
}

func TestEvaluateFreeCooling_ApproachHysteresis(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	result1 := EvaluateFreeCooling(5.0, 9.0, 500.0, "mechanical", &cfg)
	if result1.IsFreeCoolingViable {
		t.Error("In mechanical mode, approach=4.0 < minApproach should not be viable")
	}
	result2 := EvaluateFreeCooling(5.0, 9.0, 500.0, "free_cooling", &cfg)
	if !result2.IsFreeCoolingViable {
		t.Error("In free_cooling mode, approach=4.0 >= (minApproach-margin=3.0) should be viable")
	}
}

func TestSendModbusCommand_EmptyHost(t *testing.T) {
	cmd := ModbusCommand{SlaveID: 1, Address: 100, Value: 1}
	err := SendModbusCommand("", "502", cmd)
	if err == nil {
		t.Error("Expected error when host is empty")
	}
	err = SendModbusCommand("192.168.1.1", "", cmd)
	if err == nil {
		t.Error("Expected error when port is empty")
	}
}

func TestNewFreeCoolingManager_NilDB(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	mgr := NewFreeCoolingManager(nil, cfg, nil)
	if mgr == nil {
		t.Fatal("NewFreeCoolingManager should return non-nil even with nil db")
	}
	if mgr.db != nil {
		t.Error("db should be nil")
	}
	if mgr.currentEffectiveMode != "mechanical" {
		t.Errorf("default mode = %q, want %q", mgr.currentEffectiveMode, "mechanical")
	}
}

func TestFreeCoolingManager_SetCurrentMode(t *testing.T) {
	cfg := defaultFreeCoolingConfig()
	mgr := NewFreeCoolingManager(nil, cfg, nil)
	if mgr.currentEffectiveMode != "mechanical" {
		t.Errorf("initial mode = %q, want %q", mgr.currentEffectiveMode, "mechanical")
	}
	mgr.SetCurrentMode("free_cooling")
	if mgr.currentEffectiveMode != "free_cooling" {
		t.Errorf("after SetCurrentMode = %q, want %q", mgr.currentEffectiveMode, "free_cooling")
	}
	mgr.SetCurrentMode("mechanical")
	if mgr.currentEffectiveMode != "mechanical" {
		t.Errorf("after SetCurrentMode = %q, want %q", mgr.currentEffectiveMode, "mechanical")
	}
}
