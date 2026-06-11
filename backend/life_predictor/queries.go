package life_predictor

import (
	"database/sql"
	"fmt"
)

func GetLifePredictions(db *sql.DB) ([]EquipmentLifePrediction, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	rows, err := db.Query(`SELECT id, time, device_id, cumulative_run_hours, start_stop_cycles, vibration_trend, weibull_shape, weibull_scale, failure_probability, remaining_life_pct, estimated_remaining_hours, needs_overhaul, work_order_generated FROM equipment_life_predictions WHERE id IN (SELECT MAX(id) FROM equipment_life_predictions GROUP BY device_id) ORDER BY device_id`)
	if err != nil {
		return nil, fmt.Errorf("query life predictions: %w", err)
	}
	defer rows.Close()

	var result []EquipmentLifePrediction
	for rows.Next() {
		var p EquipmentLifePrediction
		if err := rows.Scan(&p.ID, &p.Time, &p.DeviceID, &p.CumulativeRunHours, &p.StartStopCycles, &p.VibrationTrend, &p.WeibullShape, &p.WeibullScale, &p.FailureProbability, &p.RemainingLifePct, &p.EstimatedRemainingH, &p.NeedsOverhaul, &p.WorkOrderGenerated); err != nil {
			return nil, fmt.Errorf("scan life prediction: %w", err)
		}
		result = append(result, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}

func GetLifePredictionByDevice(db *sql.DB, deviceID int) (*EquipmentLifePrediction, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	var p EquipmentLifePrediction
	err := db.QueryRow(`SELECT id, time, device_id, cumulative_run_hours, start_stop_cycles, vibration_trend, weibull_shape, weibull_scale, failure_probability, remaining_life_pct, estimated_remaining_hours, needs_overhaul, work_order_generated FROM equipment_life_predictions WHERE device_id = $1 ORDER BY time DESC LIMIT 1`, deviceID).Scan(&p.ID, &p.Time, &p.DeviceID, &p.CumulativeRunHours, &p.StartStopCycles, &p.VibrationTrend, &p.WeibullShape, &p.WeibullScale, &p.FailureProbability, &p.RemainingLifePct, &p.EstimatedRemainingH, &p.NeedsOverhaul, &p.WorkOrderGenerated)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query life prediction for device %d: %w", deviceID, err)
	}
	return &p, nil
}

func GetWorkOrders(db *sql.DB, status string) ([]MaintenanceWorkOrder, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	query := `SELECT id, time, device_id, order_type, priority, reason, remaining_pct, status FROM maintenance_work_orders`
	var args []interface{}
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY time DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query work orders: %w", err)
	}
	defer rows.Close()

	var result []MaintenanceWorkOrder
	for rows.Next() {
		var o MaintenanceWorkOrder
		if err := rows.Scan(&o.ID, &o.Time, &o.DeviceID, &o.OrderType, &o.Priority, &o.Reason, &o.RemainingPct, &o.Status); err != nil {
			return nil, fmt.Errorf("scan work order: %w", err)
		}
		result = append(result, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}
