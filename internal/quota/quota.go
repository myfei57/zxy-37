// Package quota manages per-line feature quotas across weekly cycles and
// releases the previous cycle's reservations on rollover.
package quota

import (
	"errors"
	"sync"
	"time"

	"predmain/internal/store"
)

// ErrQuotaExceeded is returned when a reservation would cross the limit.
var ErrQuotaExceeded = errors.New("quota: feature quota exceeded")

// ErrNoLimit is returned when reserving on a scope without a configured limit.
var ErrNoLimit = errors.New("quota: no limit configured for scope")

// ErrNoScope is returned when a device has no quota scope mapping.
var ErrNoScope = errors.New("quota: device has no scope mapping")

// CycleState is the quota snapshot of one scope.
type CycleState struct {
	Scope     string    `json:"scope"`
	Cycle     string    `json:"cycle"`
	Limit     int       `json:"limit"`
	Reserved  int       `json:"reserved"`
	Available int       `json:"available"`
	StartedAt time.Time `json:"started_at"`
}

// Manager owns quota limits, device scopes and the current cycle labels.
type Manager struct {
	store   *store.Store
	cycles  map[string]string
	limits  map[string]int
	devices map[string]string
	mu      sync.Mutex
}

// NewManager creates a quota manager backed by the reservation store.
func NewManager(st *store.Store) *Manager {
	return &Manager{
		store:   st,
		cycles:  make(map[string]string),
		limits:  make(map[string]int),
		devices: make(map[string]string),
	}
}

// SetLimit configures the weekly feature capacity of a scope.
func (m *Manager) SetLimit(scope string, limit int) error {
	if scope == "" {
		return errors.New("quota: empty scope")
	}
	if limit <= 0 {
		return errors.New("quota: limit must be positive")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.limits[scope] = limit
	if m.cycles[scope] == "" {
		m.cycles[scope] = "C1"
	}
	return nil
}

// SetDeviceScope maps a device to its quota scope.
func (m *Manager) SetDeviceScope(deviceID, scope string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[deviceID] = scope
}

// ScopeFor returns the quota scope of a device.
func (m *Manager) ScopeFor(deviceID string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	scope, ok := m.devices[deviceID]
	return scope, ok
}

func (m *Manager) cycleOf(scope string) string {
	if cycle := m.cycles[scope]; cycle != "" {
		return cycle
	}
	m.cycles[scope] = "C1"
	return m.cycles[scope]
}
