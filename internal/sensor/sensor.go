// Package sensor performs periodic sampling of raw vibration and temperature
// readings, tracks the sampling cycle boundaries and persists every reading.
package sensor

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"predmain/internal/store"
)

// DeviceSource validates that a sensor can be attached to a device.
type DeviceSource interface {
	DeviceExists(deviceID string) bool
}

// ErrUnknownDevice is returned when sampling an unregistered device.
var ErrUnknownDevice = errors.New("sensor: unknown device")

// ErrNoSensor is returned when a device has no attached sensor.
var ErrNoSensor = errors.New("sensor: no sensor attached")

// ErrInvalidRate is returned for a non-positive sampling rate.
var ErrInvalidRate = errors.New("sensor: sampling rate must be positive")

// Sensor is the sampling endpoint attached to one device.
type Sensor struct {
	ID         string    `json:"id"`
	DeviceID   string    `json:"device_id"`
	Rate       float64   `json:"rate"`
	AttachedAt time.Time `json:"attached_at"`
}

// Reading is one raw sample (mirrors store.Reading for convenience).
type Reading = store.Reading

// Manager owns attached sensors and per-device sampling cycles.
type Manager struct {
	devices DeviceSource
	store   *store.Store
	sensors map[string]*Sensor // device id -> sensor
	cycles  map[string]*cycleState
	seq     map[string]int
	mu      sync.Mutex
}

// NewManager creates a sampling manager.
func NewManager(devices DeviceSource, st *store.Store) *Manager {
	return &Manager{
		devices: devices,
		store:   st,
		sensors: make(map[string]*Sensor),
		cycles:  make(map[string]*cycleState),
		seq:     make(map[string]int),
	}
}

// Attach binds a sensor to a device with the given sampling rate.
func (m *Manager) Attach(deviceID string, rate float64) (Sensor, error) {
	if m.devices != nil && !m.devices.DeviceExists(deviceID) {
		return Sensor{}, ErrUnknownDevice
	}
	if rate <= 0 {
		return Sensor{}, ErrInvalidRate
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Sensor{
		ID:         uuid.NewString(),
		DeviceID:   deviceID,
		Rate:       rate,
		AttachedAt: time.Now().UTC(),
	}
	m.sensors[deviceID] = &s
	if _, ok := m.cycles[deviceID]; !ok {
		m.cycles[deviceID] = &cycleState{current: 1, rate: rate}
	}
	if _, ok := m.seq[deviceID]; !ok {
		m.seq[deviceID] = 0
	}
	return s, nil
}

// ListSensors returns every attached sensor sorted by device id.
func (m *Manager) ListSensors() []Sensor {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Sensor, 0, len(m.sensors))
	for _, s := range m.sensors {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].DeviceID < out[j].DeviceID
	})
	return out
}
