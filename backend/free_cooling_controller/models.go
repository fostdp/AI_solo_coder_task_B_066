package free_cooling_controller

import "time"

type FreeCoolingStatus struct {
	Time                   time.Time `json:"time"`
	OutdoorWetBulbTemp     float64   `json:"outdoor_wet_bulb_temp"`
	CoolingWaterReturnTemp float64   `json:"cooling_water_return_temp"`
	ApproachTemp           float64   `json:"approach_temp"`
	IsFreeCoolingViable    bool      `json:"is_free_cooling_viable"`
	EstimatedSavingKW      float64   `json:"estimated_saving_kw"`
	EstimatedSavingPct     float64   `json:"estimated_saving_pct"`
	CurrentMode            string    `json:"current_mode"`
	RecommendedMode        string    `json:"recommended_mode"`
	SwitchCommandSent      bool      `json:"switch_command_sent"`
}

type ModbusCommand struct {
	SlaveID int
	Address int
	Value   int
}
