package cdu_fouling_monitor

import (
	"database/sql"
	"fmt"
)

func GetCDUFoulingStatus(db *sql.DB) ([]CDUFoulingAssessment, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	rows, err := db.Query(`SELECT DISTINCT ON (device_id) id, time, device_id, supply_temp, return_temp, flow_rate, design_efficiency, current_efficiency, efficiency_drop, fouling_factor, needs_cleaning, cleaning_urgency FROM cdu_fouling_assessments ORDER BY device_id, time DESC`)
	if err != nil {
		return nil, fmt.Errorf("query cdu fouling status: %w", err)
	}
	defer rows.Close()

	var result []CDUFoulingAssessment
	for rows.Next() {
		var a CDUFoulingAssessment
		if err := rows.Scan(&a.ID, &a.Time, &a.DeviceID, &a.SupplyTemp, &a.ReturnTemp, &a.FlowRate, &a.DesignEfficiency, &a.CurrentEfficiency, &a.EfficiencyDrop, &a.FoulingFactor, &a.NeedsCleaning, &a.CleaningUrgency); err != nil {
			return nil, fmt.Errorf("scan fouling assessment: %w", err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return result, nil
}

func GetCDUFoulingHistory(db *sql.DB, deviceID int, hours int) ([]CDUFoulingAssessment, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	query := fmt.Sprintf(`SELECT id, time, device_id, supply_temp, return_temp, flow_rate, design_efficiency, current_efficiency, efficiency_drop, fouling_factor, needs_cleaning, cleaning_urgency FROM cdu_fouling_assessments WHERE device_id = $1 AND time > NOW() - INTERVAL '%d hours' ORDER BY time ASC`, hours)
	rows, err := db.Query(query, deviceID)
	if err != nil {
		return nil, fmt.Errorf("query cdu fouling history: %w", err)
	}
	defer rows.Close()

	var result []CDUFoulingAssessment
	for rows.Next() {
		var a CDUFoulingAssessment
		if err := rows.Scan(&a.ID, &a.Time, &a.DeviceID, &a.SupplyTemp, &a.ReturnTemp, &a.FlowRate, &a.DesignEfficiency, &a.CurrentEfficiency, &a.EfficiencyDrop, &a.FoulingFactor, &a.NeedsCleaning, &a.CleaningUrgency); err != nil {
			return nil, fmt.Errorf("scan fouling assessment: %w", err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return result, nil
}
