package free_cooling_controller

func EvaluateFreeCooling(outdoorWetBulbTemp, coolingWaterReturnTemp, currentCoolingPower float64, currentMode string, cfg *Config) FreeCoolingStatus {
	approachTemp := coolingWaterReturnTemp - outdoorWetBulbTemp
	hysteresis := cfg.HysteresisMargin
	var isFreeCoolingViable bool
	if currentMode == "free_cooling" {
		isFreeCoolingViable = outdoorWetBulbTemp <= (cfg.WetBulbThreshold+hysteresis) && approachTemp >= (cfg.MinApproachTemp-hysteresis)
	} else {
		isFreeCoolingViable = outdoorWetBulbTemp <= (cfg.WetBulbThreshold-hysteresis) && approachTemp >= cfg.MinApproachTemp
	}

	var estimatedSavingKW float64
	var estimatedSavingPct float64
	if isFreeCoolingViable {
		estimatedSavingKW = currentCoolingPower * cfg.EnergySavingRatio
		estimatedSavingPct = cfg.EnergySavingRatio * 100
	}

	recommendedMode := "mechanical"
	if isFreeCoolingViable {
		recommendedMode = "free_cooling"
	}

	return FreeCoolingStatus{
		OutdoorWetBulbTemp:     outdoorWetBulbTemp,
		CoolingWaterReturnTemp: coolingWaterReturnTemp,
		ApproachTemp:           approachTemp,
		IsFreeCoolingViable:    isFreeCoolingViable,
		EstimatedSavingKW:      estimatedSavingKW,
		EstimatedSavingPct:     estimatedSavingPct,
		RecommendedMode:        recommendedMode,
	}
}
