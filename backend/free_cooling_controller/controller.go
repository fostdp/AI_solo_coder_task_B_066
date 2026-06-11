package free_cooling_controller

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"net"
	"time"
)

type CoolingPowerFunc func() (float64, error)

type FreeCoolingManager struct {
	db                   *sql.DB
	cfg                  Config
	outCh                chan *FreeCoolingStatus
	modbusWriteCh        chan ModbusCommand
	currentEffectiveMode string
	lastSwitchTime       time.Time
	coolingPowerFn       CoolingPowerFunc
}

func NewFreeCoolingManager(db *sql.DB, cfg Config, coolingPowerFn CoolingPowerFunc) *FreeCoolingManager {
	return &FreeCoolingManager{
		db:                   db,
		cfg:                  cfg,
		outCh:                make(chan *FreeCoolingStatus, 8),
		modbusWriteCh:        make(chan ModbusCommand, 8),
		currentEffectiveMode: "mechanical",
		coolingPowerFn:       coolingPowerFn,
	}
}

func (m *FreeCoolingManager) Output() <-chan *FreeCoolingStatus {
	return m.outCh
}

func (m *FreeCoolingManager) ModbusOutput() <-chan ModbusCommand {
	return m.modbusWriteCh
}

func (m *FreeCoolingManager) SetCurrentMode(mode string) {
	m.currentEffectiveMode = mode
}

func (m *FreeCoolingManager) Run(ctx context.Context) {
	interval := time.Duration(m.cfg.CheckIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			status, err := m.evaluate()
			if err != nil {
				log.Printf("free cooling evaluate error: %v", err)
				continue
			}
			if status != nil {
				select {
				case m.outCh <- status:
				default:
					log.Printf("free cooling output channel full, dropping status")
				}
			}
		}
	}
}

func (m *FreeCoolingManager) evaluate() (*FreeCoolingStatus, error) {
	if m.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var outdoorWetBulbTemp float64
	err := m.db.QueryRow(`SELECT AVG(supply_temp) FROM device_telemetry dt JOIN devices d ON dt.device_id = d.id WHERE d.device_type = 'cooling_tower' AND dt.time > NOW() - INTERVAL '5 minutes'`).Scan(&outdoorWetBulbTemp)
	if err != nil {
		if err == sql.ErrNoRows {
			outdoorWetBulbTemp = 0
		} else {
			return nil, fmt.Errorf("query outdoor wet bulb temp: %w", err)
		}
	}
	if math.IsNaN(outdoorWetBulbTemp) {
		outdoorWetBulbTemp = 0
	}

	var coolingWaterReturnTemp float64
	err = m.db.QueryRow(`SELECT AVG(return_temp) FROM device_telemetry dt JOIN devices d ON dt.device_id = d.id WHERE d.device_type = 'chiller' AND dt.time > NOW() - INTERVAL '5 minutes'`).Scan(&coolingWaterReturnTemp)
	if err != nil {
		if err == sql.ErrNoRows {
			coolingWaterReturnTemp = 0
		} else {
			return nil, fmt.Errorf("query cooling water return temp: %w", err)
		}
	}
	if math.IsNaN(coolingWaterReturnTemp) {
		coolingWaterReturnTemp = 0
	}

	var currentCoolingPower float64
	if m.coolingPowerFn != nil {
		currentCoolingPower, _ = m.coolingPowerFn()
	}

	status := EvaluateFreeCooling(outdoorWetBulbTemp, coolingWaterReturnTemp, currentCoolingPower, m.currentEffectiveMode, &m.cfg)

	currentMode := m.currentEffectiveMode
	recommendedMode := status.RecommendedMode
	switchCommandSent := false

	if recommendedMode != currentMode {
		timeSinceLastSwitch := time.Since(m.lastSwitchTime)
		if !m.lastSwitchTime.IsZero() && timeSinceLastSwitch < time.Duration(m.cfg.MinSwitchIntervalSeconds)*time.Second {
			recommendedMode = currentMode
		}
	}

	if m.cfg.AutoSwitchEnabled && recommendedMode != currentMode {
		cmd := ModbusCommand{
			SlaveID: 1,
			Address: m.cfg.ModbusCommandAddress,
			Value:   m.cfg.ModbusCommandValue,
		}
		if err := SendModbusCommand(m.cfg.ModbusHost, m.cfg.ModbusPort, cmd); err != nil {
			log.Printf("free cooling modbus command error: %v", err)
		} else {
			switchCommandSent = true
			m.lastSwitchTime = time.Now()
			m.currentEffectiveMode = recommendedMode
			currentMode = recommendedMode
		}
	}

	result := &FreeCoolingStatus{
		Time:                   time.Now().UTC(),
		OutdoorWetBulbTemp:     outdoorWetBulbTemp,
		CoolingWaterReturnTemp: coolingWaterReturnTemp,
		ApproachTemp:           status.ApproachTemp,
		IsFreeCoolingViable:    status.IsFreeCoolingViable,
		EstimatedSavingKW:      status.EstimatedSavingKW,
		EstimatedSavingPct:     status.EstimatedSavingPct,
		CurrentMode:            currentMode,
		RecommendedMode:        recommendedMode,
		SwitchCommandSent:      switchCommandSent,
	}

	_, err = m.db.Exec(`INSERT INTO free_cooling_status (time, outdoor_wet_bulb_temp, cooling_water_return_temp, approach_temp, is_free_cooling_viable, estimated_saving_kw, estimated_saving_pct, current_mode, recommended_mode, switch_command_sent) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		result.Time, result.OutdoorWetBulbTemp, result.CoolingWaterReturnTemp, result.ApproachTemp,
		result.IsFreeCoolingViable, result.EstimatedSavingKW, result.EstimatedSavingPct,
		result.CurrentMode, result.RecommendedMode, result.SwitchCommandSent)
	if err != nil {
		return nil, fmt.Errorf("insert free cooling status: %w", err)
	}

	return result, nil
}

func SendModbusCommand(host, port string, cmd ModbusCommand) error {
	if host == "" || port == "" {
		return fmt.Errorf("modbus host or port not configured")
	}
	addr := fmt.Sprintf("%s:%s", host, port)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("dial modbus %s: %w", addr, err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))

	frame := make([]byte, 12)
	binary.BigEndian.PutUint16(frame[0:2], 1)
	binary.BigEndian.PutUint16(frame[2:4], 0x0000)
	binary.BigEndian.PutUint16(frame[4:6], 6)
	frame[6] = byte(cmd.SlaveID)
	frame[7] = 0x06
	binary.BigEndian.PutUint16(frame[8:10], uint16(cmd.Address))
	binary.BigEndian.PutUint16(frame[10:12], uint16(cmd.Value))

	if _, err := conn.Write(frame); err != nil {
		return fmt.Errorf("write modbus command: %w", err)
	}

	resp := make([]byte, 12)
	if _, err := conn.Read(resp); err != nil {
		return fmt.Errorf("read modbus response: %w", err)
	}

	return nil
}
