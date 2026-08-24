package store

import (
	"errors"
	"time"
)

// Reservation is a quota reservation record persisted per quota cycle.
type Reservation struct {
	ID        string    `json:"id"`
	Scope     string    `json:"scope"`
	Cycle     string    `json:"cycle"`
	Amount    int       `json:"amount"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) reservations() ([]Reservation, error) {
	var rows []Reservation
	err := s.readJSON(s.path("records", "reservations.json"), &rows)
	if errors.Is(err, ErrNotFound) {
		return []Reservation{}, nil
	}
	return rows, err
}

func (s *Store) saveReservations(rows []Reservation) error {
	return s.writeJSON(s.path("records", "reservations.json"), rows)
}

// AppendReservation adds one reservation record.
func (s *Store) AppendReservation(row Reservation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.reservations()
	if err != nil {
		return err
	}
	rows = append(rows, row)
	return s.saveReservations(rows)
}

// ActiveReserved returns the sum of active reservation amounts for a scope.
func (s *Store) ActiveReserved(scope string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.reservations()
	if err != nil {
		return 0, err
	}
	total := 0
	for _, row := range rows {
		if row.Scope == scope && row.Active {
			total += row.Amount
		}
	}
	return total, nil
}

// ResetCycleReservations closes the previous quota cycle: every active
// reservation of the scope is released and archived, and the amount released
// is returned so the next cycle starts with fresh capacity.
func (s *Store) ResetCycleReservations(scope string, nextCycle string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.reservations()
	if err != nil {
		return 0, err
	}
	released := 0
	for i := range rows {
		if rows[i].Scope == scope && rows[i].Active {
			released += rows[i].Amount
			rows[i].Active = false
			rows[i].Cycle = nextCycle
		}
	}
	if err := s.saveReservations(rows); err != nil {
		return 0, err
	}
	return released, nil
}
