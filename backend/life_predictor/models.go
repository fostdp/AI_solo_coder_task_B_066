package life_predictor

import "time"

type EquipmentLifePrediction struct {
	ID                   int       `json:"id"`
	Time                 time.Time `json:"time"`
	DeviceID             int       `json:"device_id"`
	CumulativeRunHours   float64   `json:"cumulative_run_hours"`
	StartStopCycles      int       `json:"start_stop_cycles"`
	VibrationTrend       float64   `json:"vibration_trend"`
	WeibullShape         float64   `json:"weibull_shape"`
	WeibullScale         float64   `json:"weibull_scale"`
	FailureProbability   float64   `json:"failure_probability"`
	RemainingLifePct     float64   `json:"remaining_life_pct"`
	EstimatedRemainingH  float64   `json:"estimated_remaining_hours"`
	NeedsOverhaul        bool      `json:"needs_overhaul"`
	WorkOrderGenerated   bool      `json:"work_order_generated"`
	DataPointCount       int       `json:"data_point_count"`
	ConfidenceLevel      float64   `json:"confidence_level"`
	PriorWeight          float64   `json:"prior_weight"`
}

type MaintenanceWorkOrder struct {
	ID           int       `json:"id"`
	Time         time.Time `json:"time"`
	DeviceID     int       `json:"device_id"`
	OrderType    string    `json:"order_type"`
	Priority     string    `json:"priority"`
	Reason       string    `json:"reason"`
	RemainingPct float64   `json:"remaining_pct"`
	Status       string    `json:"status"`
}
