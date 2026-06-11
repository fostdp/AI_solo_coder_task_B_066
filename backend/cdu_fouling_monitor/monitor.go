package cdu_fouling_monitor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"
)

type FoulingDetector struct {
	db                *sql.DB
	cfg               Config
	outCh             chan []CDUFoulingAssessment
	efficiencyHistory map[int][]float64
	mu                sync.Mutex
}

func NewFoulingDetector(db *sql.DB, cfg Config) *FoulingDetector {
	return &FoulingDetector{
		db:                db,
		cfg:               cfg,
		outCh:             make(chan []CDUFoulingAssessment, 8),
		efficiencyHistory: make(map[int][]float64),
	}
}

func (d *FoulingDetector) Output() <-chan []CDUFoulingAssessment {
	return d.outCh
}

func (d *FoulingDetector) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(d.cfg.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			assessments, err := d.detect()
			if err != nil {
				log.Printf("fouling detection error: %v", err)
				continue
			}
			if len(assessments) > 0 {
				select {
				case d.outCh <- assessments:
				default:
					log.Printf("fouling output channel full, dropping assessments")
				}
			}
		}
	}
}

func (d *FoulingDetector) detect() ([]CDUFoulingAssessment, error) {
	if d.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	rows, err := d.db.Query(`SELECT DISTINCT ON (dt.device_id) dt.device_id, dt.supply_temp, dt.return_temp, dt.flow_rate FROM device_telemetry dt JOIN devices d ON dt.device_id = d.id WHERE d.device_type = 'cdu' ORDER BY dt.device_id, dt.time DESC`)
	if err != nil {
		return nil, fmt.Errorf("query cdu telemetry: %w", err)
	}
	defer rows.Close()

	type cduReading struct {
		deviceID   int
		supplyTemp float64
		returnTemp float64
		flowRate   float64
	}

	var readings []cduReading
	for rows.Next() {
		var r cduReading
		if err := rows.Scan(&r.deviceID, &r.supplyTemp, &r.returnTemp, &r.flowRate); err != nil {
			return nil, fmt.Errorf("scan cdu reading: %w", err)
		}
		readings = append(readings, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	var cleaningNeeded []CDUFoulingAssessment

	for _, r := range readings {
		loadRatio := r.flowRate / d.cfg.DesignFlowRate
		if d.cfg.DesignFlowRate <= 0 {
			loadRatio = 0
		}
		if loadRatio < d.cfg.MinLoadRatio {
			continue
		}

		d.mu.Lock()
		d.efficiencyHistory[r.deviceID] = append(d.efficiencyHistory[r.deviceID], 0)
		historyLen := len(d.efficiencyHistory[r.deviceID])
		d.mu.Unlock()

		assessment := CalculateFoulingAssessment(r.supplyTemp, r.returnTemp, r.flowRate, &d.cfg, d.getSmoothedHistory(r.deviceID))

		d.mu.Lock()
		d.efficiencyHistory[r.deviceID][historyLen-1] = assessment.NormalizedEfficiency
		if d.cfg.SmoothingWindowSize > 0 && len(d.efficiencyHistory[r.deviceID]) > d.cfg.SmoothingWindowSize {
			d.efficiencyHistory[r.deviceID] = d.efficiencyHistory[r.deviceID][len(d.efficiencyHistory[r.deviceID])-d.cfg.SmoothingWindowSize:]
		}
		d.mu.Unlock()

		assessment.DeviceID = r.deviceID

		err := d.db.QueryRow(`INSERT INTO cdu_fouling_assessments (time, device_id, supply_temp, return_temp, flow_rate, design_efficiency, current_efficiency, efficiency_drop, fouling_factor, needs_cleaning, cleaning_urgency, normalized_efficiency, smoothed_efficiency, load_ratio) VALUES (NOW(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id, time`,
			assessment.DeviceID, assessment.SupplyTemp, assessment.ReturnTemp, assessment.FlowRate,
			assessment.DesignEfficiency, assessment.CurrentEfficiency, assessment.EfficiencyDrop,
			assessment.FoulingFactor, assessment.NeedsCleaning, assessment.CleaningUrgency,
			assessment.NormalizedEfficiency, assessment.SmoothedEfficiency, assessment.LoadRatio).Scan(&assessment.ID, &assessment.Time)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			log.Printf("insert fouling assessment for device %d: %v", r.deviceID, err)
			continue
		}

		if assessment.NeedsCleaning {
			cleaningNeeded = append(cleaningNeeded, assessment)
		}
	}

	return cleaningNeeded, nil
}

func (d *FoulingDetector) getSmoothedHistory(deviceID int) []float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	history := d.efficiencyHistory[deviceID]
	if len(history) == 0 {
		return nil
	}
	result := make([]float64, len(history))
	copy(result, history)
	return result
}
