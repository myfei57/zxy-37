package store

import (
	"errors"
	"time"
)

// ModelRecord is a persisted health model definition.
type ModelRecord struct {
	Version      string    `json:"version"`
	Coefficients []float64 `json:"coefficients"`
	Bias         float64   `json:"bias"`
	Ready        bool      `json:"ready"`
	Active       bool      `json:"active"`
	PublishedAt  time.Time `json:"published_at"`
}

// SaveModel upserts one model definition.
func (s *Store) SaveModel(rec ModelRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.models()
	if err != nil {
		return err
	}
	replaced := false
	for i := range rows {
		if rows[i].Version == rec.Version {
			rows[i] = rec
			replaced = true
			break
		}
	}
	if !replaced {
		rows = append(rows, rec)
	}
	return s.writeJSON(s.path("records", "models.json"), rows)
}

func (s *Store) models() ([]ModelRecord, error) {
	var rows []ModelRecord
	err := s.readJSON(s.path("records", "models.json"), &rows)
	if errors.Is(err, ErrNotFound) {
		return []ModelRecord{}, nil
	}
	return rows, err
}

// LoadModels returns all persisted model definitions, newest first.
func (s *Store) LoadModels() ([]ModelRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.models()
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}

// MarkModelActive flags one model version as the active one and clears the
// active flag on every other version.
func (s *Store) MarkModelActive(version string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.models()
	if err != nil {
		return err
	}
	for i := range rows {
		rows[i].Active = rows[i].Version == version
	}
	return s.writeJSON(s.path("records", "models.json"), rows)
}
