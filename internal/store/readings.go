package store

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Reading is a single raw sensor sample persisted per device and cycle.
type Reading struct {
	DeviceID string    `json:"device_id"`
	Cycle    int       `json:"cycle"`
	Seq      int       `json:"seq"`
	Value    float64   `json:"value"`
	At       time.Time `json:"at"`
}

// FeatureRecord is an extracted feature batch persisted for the console.
type FeatureRecord struct {
	ID         string    `json:"id"`
	DeviceID   string    `json:"device_id"`
	Window     int       `json:"window"`
	RMS        float64   `json:"rms"`
	Peak       float64   `json:"peak"`
	SampleRate float64   `json:"sample_rate"`
	Count      int       `json:"count"`
	Normalized bool      `json:"normalized"`
	At         time.Time `json:"at"`
}

// SaveReadings persists all readings of one device cycle.
func (s *Store) SaveReadings(deviceID string, cycle int, readings []Reading) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.path("readings", deviceID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return s.writeJSON(filepath.Join(dir, strconv.Itoa(cycle)+".json"), readings)
}

// LoadReadings returns the persisted readings of one device cycle.
func (s *Store) LoadReadings(deviceID string, cycle int) ([]Reading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var readings []Reading
	err := s.readJSON(s.path("readings", deviceID, strconv.Itoa(cycle)+".json"), &readings)
	if errors.Is(err, ErrNotFound) {
		return []Reading{}, nil
	}
	return readings, err
}

// ListReadingCycles returns the cycle numbers persisted for a device.
func (s *Store) ListReadingCycles(deviceID string) ([]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.path("readings", deviceID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var cycles []int
	for _, entry := range entries {
		name := entry.Name()
		if filepath.Ext(name) != ".json" {
			continue
		}
		number, convErr := strconv.Atoi(name[:len(name)-len(".json")])
		if convErr == nil {
			cycles = append(cycles, number)
		}
	}
	return cycles, nil
}

// SaveFeature persists one extracted feature batch.
func (s *Store) SaveFeature(rec FeatureRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var records []FeatureRecord
	err := s.readJSON(s.path("records", "features.json"), &records)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	records = append(records, rec)
	return s.writeJSON(s.path("records", "features.json"), records)
}

// LoadFeatures returns persisted feature batches, newest first.
func (s *Store) LoadFeatures(deviceID string) ([]FeatureRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var records []FeatureRecord
	err := s.readJSON(s.path("records", "features.json"), &records)
	if errors.Is(err, ErrNotFound) {
		return []FeatureRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	if deviceID == "" {
		return records, nil
	}
	filtered := make([]FeatureRecord, 0, len(records))
	for _, rec := range records {
		if rec.DeviceID == deviceID {
			filtered = append(filtered, rec)
		}
	}
	return filtered, nil
}
