package cdu_fouling_monitor

type Config struct {
	CheckIntervalSeconds    int     `json:"check_interval_seconds"`
	EfficiencyDropThreshold float64 `json:"efficiency_drop_threshold"`
	DesignHeatTransferCoeff float64 `json:"design_heat_transfer_coeff"`
	CPFluid                 float64 `json:"cp_fluid"`
	DesignTempDiff          float64 `json:"design_temp_diff"`
	DesignFlowRate          float64 `json:"design_flow_rate"`
	SmoothingWindowSize     int     `json:"smoothing_window_size"`
	MinLoadRatio            float64 `json:"min_load_ratio"`
	NormalizationEnabled    bool    `json:"normalization_enabled"`
}
