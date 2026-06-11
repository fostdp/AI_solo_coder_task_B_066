package carbon_tracker

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"sync"
	"time"
)

type CoolingPowerFunc func() (float64, error)

type CarbonTracker struct {
	db              *sql.DB
	cfg             Config
	outCh           chan *CarbonEmissionRecord
	coolingPowerFn  CoolingPowerFunc
	mu              sync.Mutex
	lastAggregation time.Time
	aggregatedData  *AggregatedData
}

type AggregatedData struct {
	AvgPowerKW       float64
	TotalEnergyKWh   float64
	TotalEmissionTon float64
	SampleCount      int
	ComputedAt       time.Time
}

func NewCarbonTracker(db *sql.DB, cfg Config, coolingPowerFn CoolingPowerFunc) *CarbonTracker {
	return &CarbonTracker{
		db:             db,
		cfg:            cfg,
		outCh:          make(chan *CarbonEmissionRecord, 8),
		coolingPowerFn: coolingPowerFn,
	}
}

func (t *CarbonTracker) Output() <-chan *CarbonEmissionRecord {
	return t.outCh
}

func (t *CarbonTracker) UpdateEmissionFactor(factor float64) error {
	if factor <= 0 {
		return fmt.Errorf("emission factor must be positive")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cfg.EmissionFactor = factor
	return nil
}

func (t *CarbonTracker) GetEffectiveFactor() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	f := t.cfg.EmissionFactor
	if f <= 0 {
		f = t.cfg.DefaultEmissionFactor
	}
	if f <= 0 {
		f = 0.5810
	}
	return f
}

func (t *CarbonTracker) Run(ctx context.Context) {
	calcTicker := time.NewTicker(time.Duration(t.cfg.CalculateIntervalSeconds) * time.Second)
	defer calcTicker.Stop()

	aggInterval := t.cfg.AggregateIntervalSeconds
	if aggInterval <= 0 {
		aggInterval = t.cfg.CalculateIntervalSeconds * 6
	}
	aggTicker := time.NewTicker(time.Duration(aggInterval) * time.Second)
	defer aggTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-calcTicker.C:
			record, err := t.calculate()
			if err != nil {
				log.Printf("carbon calculation error: %v", err)
				continue
			}
			if record != nil {
				select {
				case t.outCh <- record:
				default:
					log.Printf("carbon output channel full, dropping record")
				}
			}
		case <-aggTicker.C:
			if err := t.aggregate(); err != nil {
				log.Printf("carbon aggregation error: %v", err)
			}
		}
	}
}

func (t *CarbonTracker) calculate() (*CarbonEmissionRecord, error) {
	if t.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var totalPowerKW float64
	if t.coolingPowerFn != nil {
		var err error
		totalPowerKW, err = t.coolingPowerFn()
		if err != nil {
			log.Printf("carbon get cooling power error: %v", err)
			totalPowerKW = 0
		}
	}

	effectiveFactor := t.GetEffectiveFactor()

	var lastCumulative float64
	err := t.db.QueryRow(`SELECT COALESCE(cumulative_emission, 0) FROM carbon_emission_records ORDER BY time DESC LIMIT 1`).Scan(&lastCumulative)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query last cumulative emission: %w", err)
	}

	record := CalculateCarbonEmission(totalPowerKW, lastCumulative, effectiveFactor, &t.cfg)

	_, err = t.db.Exec(`INSERT INTO carbon_emission_records (time, total_power_kw, emission_factor, emission_rate, cumulative_emission, carbon_quota, quota_remaining, quota_exceeded, carbon_intensity) VALUES (NOW(), $1, $2, $3, $4, $5, $6, $7, $8)`,
		record.TotalPowerKW, record.EmissionFactor, record.EmissionRate, record.CumulativeEmission, record.CarbonQuota, record.QuotaRemaining, record.QuotaExceeded, record.CarbonIntensity)
	if err != nil {
		return nil, fmt.Errorf("insert carbon emission record: %w", err)
	}

	if record.QuotaExceeded || (record.CarbonQuota > 0 && record.QuotaRemaining/record.CarbonQuota < 1-t.cfg.QuotaWarningThreshold) {
		var pendingExists bool
		err = t.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM carbon_credit_suggestions WHERE status = 'pending')`).Scan(&pendingExists)
		if err != nil {
			log.Printf("check pending credit suggestions: %v", err)
		} else if !pendingExists {
			excessEmission := math.Max(0, record.CumulativeEmission-record.CarbonQuota)
			creditsNeeded := excessEmission
			estimatedCost := creditsNeeded * t.cfg.CreditPricePerTon
			reason := fmt.Sprintf("Carbon quota warning: cumulative emission %.4f tons, quota %.4f tons, remaining %.4f tons (%.1f%%)", record.CumulativeEmission, record.CarbonQuota, record.QuotaRemaining, record.QuotaRemaining/record.CarbonQuota*100)
			if record.QuotaExceeded {
				reason = fmt.Sprintf("Carbon quota exceeded: cumulative emission %.4f tons exceeds quota %.4f tons by %.4f tons", record.CumulativeEmission, record.CarbonQuota, -record.QuotaRemaining)
			}
			_, err = t.db.Exec(`INSERT INTO carbon_credit_suggestions (time, excess_emission, credits_needed, estimated_cost, reason, status) VALUES (NOW(), $1, $2, $3, $4, $5)`,
				excessEmission, creditsNeeded, estimatedCost, reason, "pending")
			if err != nil {
				log.Printf("insert carbon credit suggestion: %v", err)
			}
		}
	}

	var result CarbonEmissionRecord
	err = t.db.QueryRow(`SELECT time, total_power_kw, emission_factor, emission_rate, cumulative_emission, carbon_quota, quota_remaining, quota_exceeded, carbon_intensity FROM carbon_emission_records ORDER BY time DESC LIMIT 1`).Scan(
		&result.Time, &result.TotalPowerKW, &result.EmissionFactor, &result.EmissionRate, &result.CumulativeEmission, &result.CarbonQuota, &result.QuotaRemaining, &result.QuotaExceeded, &result.CarbonIntensity)
	if err != nil {
		return nil, fmt.Errorf("query new carbon record: %w", err)
	}

	return &result, nil
}

func (t *CarbonTracker) aggregate() error {
	if t.db == nil {
		return fmt.Errorf("database not initialized")
	}

	var avgPower float64
	var sampleCount int
	err := t.db.QueryRow(`SELECT AVG(total_power_kw), COUNT(*) FROM carbon_emission_records WHERE time > NOW() - INTERVAL '1 hour'`).Scan(&avgPower, &sampleCount)
	if err != nil {
		return fmt.Errorf("aggregate carbon data: %w", err)
	}

	var totalEmission float64
	err = t.db.QueryRow(`SELECT COALESCE(cumulative_emission, 0) FROM carbon_emission_records ORDER BY time DESC LIMIT 1`).Scan(&totalEmission)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("aggregate total emission: %w", err)
	}

	t.mu.Lock()
	t.aggregatedData = &AggregatedData{
		AvgPowerKW:       avgPower,
		TotalEmissionTon: totalEmission,
		SampleCount:      sampleCount,
		ComputedAt:       time.Now().UTC(),
	}
	t.lastAggregation = time.Now()
	t.mu.Unlock()

	return nil
}

func (t *CarbonTracker) GetAggregatedData() *AggregatedData {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.aggregatedData
}
