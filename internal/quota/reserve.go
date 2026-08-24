package quota

import (
	"time"

	"github.com/google/uuid"

	"predmain/internal/store"
)

// Reserve books feature capacity for a scope in the current cycle.
func (m *Manager) Reserve(scope string, amount int) error {
	if amount <= 0 {
		return errorsQuota("reservation amount must be positive")
	}
	m.mu.Lock()
	limit, ok := m.limits[scope]
	if !ok {
		m.mu.Unlock()
		return ErrNoLimit
	}
	cycle := m.cycleOf(scope)
	m.mu.Unlock()

	reserved, err := m.store.ActiveReserved(scope)
	if err != nil {
		return err
	}
	if reserved+amount > limit {
		return ErrQuotaExceeded
	}
	return m.store.AppendReservation(store.Reservation{
		ID:        uuid.NewString(),
		Scope:     scope,
		Cycle:     cycle,
		Amount:    amount,
		Active:    true,
		CreatedAt: time.Now().UTC(),
	})
}

// ReserveFeature reserves quota for one extracted feature batch.
func (m *Manager) ReserveFeature(deviceID string, amount int) error {
	m.mu.Lock()
	scope, ok := m.devices[deviceID]
	m.mu.Unlock()
	if !ok {
		return ErrNoScope
	}
	return m.Reserve(scope, amount)
}

// State returns the quota snapshot of a scope.
func (m *Manager) State(scope string) (CycleState, error) {
	m.mu.Lock()
	limit, ok := m.limits[scope]
	cycle := m.cycleOf(scope)
	m.mu.Unlock()
	if !ok {
		return CycleState{}, ErrNoLimit
	}
	reserved, err := m.store.ActiveReserved(scope)
	if err != nil {
		return CycleState{}, err
	}
	return CycleState{
		Scope:     scope,
		Cycle:     cycle,
		Limit:     limit,
		Reserved:  reserved,
		Available: limit - reserved,
		StartedAt: time.Now().UTC(),
	}, nil
}

func errorsQuota(message string) error {
	return &quotaError{message: message}
}

type quotaError struct {
	message string
}

func (e *quotaError) Error() string {
	return "quota: " + e.message
}
