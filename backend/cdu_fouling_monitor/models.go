package cdu_fouling_monitor

import "time"

type CDUFoulingAssessment struct {
	ID                   int       `json:"id"`
	Time                 time.Time `json:"time"`
	DeviceID             int       `json:"device_id"`
	SupplyTemp           float64   `json:"supply_temp"`
	ReturnTemp           float64   `json:"return_temp"`
	FlowRate             float64   `json:"flow_rate"`
	DesignEfficiency     float64   `json:"design_efficiency"`
	CurrentEfficiency    float64   `json:"current_efficiency"`
	NormalizedEfficiency float64   `json:"normalized_efficiency"`
	SmoothedEfficiency   float64   `json:"smoothed_efficiency"`
	EfficiencyDrop       float64   `json:"efficiency_drop"`
	FoulingFactor        float64   `json:"fouling_factor"`
	NeedsCleaning        bool      `json:"needs_cleaning"`
	CleaningUrgency      string    `json:"cleaning_urgency"`
	LoadRatio            float64   `json:"load_ratio"`
}
