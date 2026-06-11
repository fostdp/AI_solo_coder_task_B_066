package carbon_tracker

func CalculateCarbonEmission(totalPowerKW, lastCumulative float64, effectiveFactor float64, cfg *Config) CarbonEmissionRecord {
	if effectiveFactor <= 0 {
		effectiveFactor = cfg.DefaultEmissionFactor
	}
	if effectiveFactor <= 0 {
		effectiveFactor = 0.5810
	}
	emissionRate := totalPowerKW * effectiveFactor
	intervalHours := float64(cfg.CalculateIntervalSeconds) / 3600.0
	incrementalEmission := emissionRate * intervalHours / 1000.0
	cumulativeEmission := lastCumulative + incrementalEmission
	carbonQuota := cfg.AnnualQuota
	quotaRemaining := carbonQuota - cumulativeEmission
	quotaExceeded := quotaRemaining < 0

	var carbonIntensity float64
	if totalPowerKW > 0 {
		carbonIntensity = emissionRate / totalPowerKW * 1000
	}

	return CarbonEmissionRecord{
		TotalPowerKW:       totalPowerKW,
		EmissionFactor:     effectiveFactor,
		EmissionRate:       emissionRate,
		CumulativeEmission: cumulativeEmission,
		CarbonQuota:        carbonQuota,
		QuotaRemaining:     quotaRemaining,
		QuotaExceeded:      quotaExceeded,
		CarbonIntensity:    carbonIntensity,
	}
}

func ShouldGenerateCreditSuggestion(cumulativeEmission, carbonQuota, quotaWarningThreshold float64) bool {
	quotaRemaining := carbonQuota - cumulativeEmission
	quotaExceeded := quotaRemaining < 0
	return quotaExceeded || (carbonQuota > 0 && quotaRemaining/carbonQuota < 1-quotaWarningThreshold)
}
