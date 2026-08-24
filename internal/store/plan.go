package store

import (
	"errors"
	"time"
)

// PlanRecord is a persisted maintenance plan advice.
type PlanRecord struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	Urgency   string    `json:"urgency"`
	Action    string    `json:"action"`
	Score     float64   `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

// SavePlan appends one plan advice record.
func (s *Store) SavePlan(rec PlanRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.plans()
	if err != nil {
		return err
	}
	rows = append(rows, rec)
	return s.writeJSON(s.path("records", "plans.json"), rows)
}

func (s *Store) plans() ([]PlanRecord, error) {
	var rows []PlanRecord
	err := s.readJSON(s.path("records", "plans.json"), &rows)
	if errors.Is(err, ErrNotFound) {
		return []PlanRecord{}, nil
	}
	return rows, err
}

// LoadPlans returns persisted plans, newest first.
func (s *Store) LoadPlans(deviceID string) ([]PlanRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.plans()
	if err != nil {
		return nil, err
	}
	if deviceID != "" {
		filtered := make([]PlanRecord, 0, len(rows))
		for _, row := range rows {
			if row.DeviceID == deviceID {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}
