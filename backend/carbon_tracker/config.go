package carbon_tracker

type Config struct {
	CalculateIntervalSeconds int     `json:"calculate_interval_seconds"`
	AggregateIntervalSeconds int     `json:"aggregate_interval_seconds"`
	EmissionFactor           float64 `json:"emission_factor"`
	DefaultEmissionFactor    float64 `json:"default_emission_factor"`
	AnnualQuota              float64 `json:"annual_quota"`
	CreditPricePerTon        float64 `json:"credit_price_per_ton"`
	QuotaWarningThreshold    float64 `json:"quota_warning_threshold"`
}
