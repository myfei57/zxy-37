package model

import "time"

// ScoreResult is one health score computed with a model version.
type ScoreResult struct {
	Version string    `json:"version"`
	Value   float64   `json:"value"`
	At      time.Time `json:"at"`
}

// Active returns the currently active model. Callers must read it per score
// so a freshly published model takes effect immediately.
func (m *Manager) Active() *Model {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

// Score computes the health score with the currently active model.
func (m *Manager) Score(features []float64) (ScoreResult, error) {
	active := m.Active()
	if active == nil {
		return ScoreResult{}, ErrNoActiveModel
	}
	return ScoreResult{
		Version: active.Version,
		Value:   active.Score(features),
		At:      time.Now().UTC(),
	}, nil
}

// ActiveVersion returns the version label of the active model.
func (m *Manager) ActiveVersion() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return ""
	}
	return m.active.Version
}
