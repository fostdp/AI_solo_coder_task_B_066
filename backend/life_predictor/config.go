package life_predictor

type Config struct {
	CheckIntervalSeconds int     `json:"check_interval_seconds"`
	DefaultShape         float64 `json:"default_shape"`
	DefaultScale         float64 `json:"default_scale"`
	OverhaulThreshold    float64 `json:"overhaul_threshold"`
	VibrationBaseline    float64 `json:"vibration_baseline"`
	VibrationWeight      float64 `json:"vector_weight"`
	PriorShape           float64 `json:"prior_shape"`
	PriorScale           float64 `json:"prior_scale"`
	PriorWeight          float64 `json:"prior_weight"`
	MinDataPoints        int     `json:"min_data_points"`
}
