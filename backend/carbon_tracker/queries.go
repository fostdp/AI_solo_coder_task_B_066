package carbon_tracker

import (
	"database/sql"
	"fmt"
)

func GetCarbonCurrent(db *sql.DB) (*CarbonEmissionRecord, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	var record CarbonEmissionRecord
	err := db.QueryRow(`SELECT time, total_power_kw, emission_factor, emission_rate, cumulative_emission, carbon_quota, quota_remaining, quota_exceeded, carbon_intensity FROM carbon_emission_records ORDER BY time DESC LIMIT 1`).Scan(
		&record.Time, &record.TotalPowerKW, &record.EmissionFactor, &record.EmissionRate, &record.CumulativeEmission, &record.CarbonQuota, &record.QuotaRemaining, &record.QuotaExceeded, &record.CarbonIntensity)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query current carbon: %w", err)
	}
	return &record, nil
}

func GetCarbonTrend(db *sql.DB, hours int) ([]CarbonEmissionRecord, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	query := fmt.Sprintf(`SELECT time, total_power_kw, emission_factor, emission_rate, cumulative_emission, carbon_quota, quota_remaining, quota_exceeded, carbon_intensity FROM carbon_emission_records WHERE time > NOW() - INTERVAL '%d hours' ORDER BY time ASC`, hours)
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query carbon trend: %w", err)
	}
	defer rows.Close()

	var result []CarbonEmissionRecord
	for rows.Next() {
		var r CarbonEmissionRecord
		if err := rows.Scan(&r.Time, &r.TotalPowerKW, &r.EmissionFactor, &r.EmissionRate, &r.CumulativeEmission, &r.CarbonQuota, &r.QuotaRemaining, &r.QuotaExceeded, &r.CarbonIntensity); err != nil {
			return nil, fmt.Errorf("scan carbon record: %w", err)
		}
		result = append(result, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}

func GetCarbonCreditSuggestions(db *sql.DB) ([]CarbonCreditSuggestion, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	rows, err := db.Query(`SELECT id, time, excess_emission, credits_needed, estimated_cost, reason, status FROM carbon_credit_suggestions WHERE status = 'pending' ORDER BY time DESC`)
	if err != nil {
		return nil, fmt.Errorf("query carbon credit suggestions: %w", err)
	}
	defer rows.Close()

	var result []CarbonCreditSuggestion
	for rows.Next() {
		var s CarbonCreditSuggestion
		if err := rows.Scan(&s.ID, &s.Time, &s.ExcessEmission, &s.CreditsNeeded, &s.EstimatedCost, &s.Reason, &s.Status); err != nil {
			return nil, fmt.Errorf("scan carbon credit suggestion: %w", err)
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}
