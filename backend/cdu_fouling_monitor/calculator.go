package cdu_fouling_monitor

import "math"

func CalculateFoulingAssessment(supplyTemp, returnTemp, flowRate float64, cfg *Config, smoothedEfficiencies []float64) CDUFoulingAssessment {
	cp := cfg.CPFluid
	designHeatTransfer := cfg.DesignHeatTransferCoeff * cfg.DesignTempDiff
	actualHeatTransfer := flowRate * cp * (returnTemp - supplyTemp)
	currentEfficiency := math.Max(0.0, math.Min(1.0, actualHeatTransfer/designHeatTransfer))

	var loadRatio float64
	if flowRate > 0 && cfg.DesignFlowRate > 0 {
		loadRatio = flowRate / cfg.DesignFlowRate
	}

	normalizedEfficiency := currentEfficiency
	if cfg.NormalizationEnabled && loadRatio > 0 {
		denom := math.Max(loadRatio, 1.0)
		normalizedEfficiency = math.Max(0.0, math.Min(1.0, currentEfficiency/denom))
	}

	smoothedEfficiency := normalizedEfficiency
	if len(smoothedEfficiencies) > 0 {
		var sum float64
		for _, v := range smoothedEfficiencies {
			sum += v
		}
		smoothedEfficiency = sum / float64(len(smoothedEfficiencies))
	}

	var efficiencyDrop float64
	if smoothedEfficiency < 1.0 {
		efficiencyDrop = 1.0 - smoothedEfficiency
	}

	var foulingFactor float64
	if smoothedEfficiency > 0 {
		foulingFactor = 1.0/smoothedEfficiency - 1.0
	} else {
		foulingFactor = 999
	}

	needsCleaning := efficiencyDrop >= cfg.EfficiencyDropThreshold

	cleaningUrgency := ""
	if efficiencyDrop >= 0.30 {
		cleaningUrgency = "high"
	} else if efficiencyDrop >= 0.15 {
		cleaningUrgency = "medium"
	}

	return CDUFoulingAssessment{
		SupplyTemp:           supplyTemp,
		ReturnTemp:           returnTemp,
		FlowRate:             flowRate,
		DesignEfficiency:     1.0,
		CurrentEfficiency:    currentEfficiency,
		NormalizedEfficiency: normalizedEfficiency,
		SmoothedEfficiency:   smoothedEfficiency,
		EfficiencyDrop:       efficiencyDrop,
		FoulingFactor:        foulingFactor,
		NeedsCleaning:        needsCleaning,
		CleaningUrgency:      cleaningUrgency,
		LoadRatio:            loadRatio,
	}
}
