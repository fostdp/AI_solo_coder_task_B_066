package carbon_tracker

import "time"

type CarbonEmissionRecord struct {
	Time               time.Time `json:"time"`
	TotalPowerKW       float64   `json:"total_power_kw"`
	EmissionFactor     float64   `json:"emission_factor"`
	EmissionRate       float64   `json:"emission_rate"`
	CumulativeEmission float64   `json:"cumulative_emission"`
	CarbonQuota        float64   `json:"carbon_quota"`
	QuotaRemaining     float64   `json:"quota_remaining"`
	QuotaExceeded      bool      `json:"quota_exceeded"`
	CarbonIntensity    float64   `json:"carbon_intensity"`
}

type CarbonCreditSuggestion struct {
	ID             int       `json:"id"`
	Time           time.Time `json:"time"`
	ExcessEmission float64   `json:"excess_emission"`
	CreditsNeeded  float64   `json:"credits_needed"`
	EstimatedCost  float64   `json:"estimated_cost"`
	Reason         string    `json:"reason"`
	Status         string    `json:"status"`
}
