package free_cooling_controller

import (
	"database/sql"
	"fmt"
)

func GetFreeCoolingStatus(db *sql.DB) (*FreeCoolingStatus, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	var s FreeCoolingStatus
	err := db.QueryRow(`SELECT time, outdoor_wet_bulb_temp, cooling_water_return_temp, approach_temp, is_free_cooling_viable, estimated_saving_kw, estimated_saving_pct, current_mode, recommended_mode, switch_command_sent FROM free_cooling_status ORDER BY time DESC LIMIT 1`).Scan(
		&s.Time, &s.OutdoorWetBulbTemp, &s.CoolingWaterReturnTemp, &s.ApproachTemp,
		&s.IsFreeCoolingViable, &s.EstimatedSavingKW, &s.EstimatedSavingPct,
		&s.CurrentMode, &s.RecommendedMode, &s.SwitchCommandSent)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query free cooling status: %w", err)
	}
	return &s, nil
}

func GetFreeCoolingHistory(db *sql.DB, hours int) ([]FreeCoolingStatus, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	query := fmt.Sprintf(`SELECT time, outdoor_wet_bulb_temp, cooling_water_return_temp, approach_temp, is_free_cooling_viable, estimated_saving_kw, estimated_saving_pct, current_mode, recommended_mode, switch_command_sent FROM free_cooling_status WHERE time > NOW() - INTERVAL '%d hours' ORDER BY time ASC`, hours)
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query free cooling history: %w", err)
	}
	defer rows.Close()

	var result []FreeCoolingStatus
	for rows.Next() {
		var s FreeCoolingStatus
		if err := rows.Scan(&s.Time, &s.OutdoorWetBulbTemp, &s.CoolingWaterReturnTemp, &s.ApproachTemp,
			&s.IsFreeCoolingViable, &s.EstimatedSavingKW, &s.EstimatedSavingPct,
			&s.CurrentMode, &s.RecommendedMode, &s.SwitchCommandSent); err != nil {
			return nil, fmt.Errorf("scan free cooling history: %w", err)
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}
