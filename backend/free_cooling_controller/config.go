package free_cooling_controller

type Config struct {
	CheckIntervalSeconds     int     `json:"check_interval_seconds"`
	WetBulbThreshold         float64 `json:"wet_bulb_threshold"`
	MinApproachTemp          float64 `json:"min_approach_temp"`
	EnergySavingRatio        float64 `json:"energy_saving_ratio"`
	AutoSwitchEnabled        bool    `json:"auto_switch_enabled"`
	ModbusCommandAddress     int     `json:"modbus_command_address"`
	ModbusCommandValue       int     `json:"modbus_command_value"`
	HysteresisMargin         float64 `json:"hysteresis_margin"`
	MinSwitchIntervalSeconds int     `json:"min_switch_interval_seconds"`
	ModbusHost               string
	ModbusPort               string
}
