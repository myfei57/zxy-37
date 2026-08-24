// Package device manages equipment registration, health state transitions,
// calibration and recovery. Device state changes stay ordered with score
// records so alarms and plans always observe the current status.
package device

import (
	"errors"
	"time"
)

// Status is the equipment health state machine state.
type Status string

const (
	// StatusOnline means the equipment runs within normal limits.
	StatusOnline Status = "online"
	// StatusDegrading means the health score dropped but no alarm is active.
	StatusDegrading Status = "degrading"
	// StatusAlert means an active alarm is raised for the equipment.
	StatusAlert Status = "alert"
	// StatusMaintenance means the equipment is under maintenance.
	StatusMaintenance Status = "maintenance"
)

// ErrUnknownDevice is returned when a device id cannot be resolved.
var ErrUnknownDevice = errors.New("device: unknown device")

// ErrInvalidStatus is returned for an unknown state value.
var ErrInvalidStatus = errors.New("device: invalid status")

// Device is one monitored piece of rotating equipment.
type Device struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	LineID         string    `json:"line_id"`
	Status         Status    `json:"status"`
	SensorID       string    `json:"sensor_id,omitempty"`
	CalibratedAt   time.Time `json:"calibrated_at,omitempty"`
	CalibrationSeq int       `json:"calibration_seq"`
	RegisteredAt   time.Time `json:"registered_at"`
}
