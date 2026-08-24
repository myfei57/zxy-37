// Package model manages health scoring model versions, publishing, retraining
// and the active model switch used by scoring and trend evaluation.
package model

import (
	"errors"
	"sync"
	"time"

	"predmain/internal/store"
)

// ErrEmptyVersion is returned when a model has no version label.
var ErrEmptyVersion = errors.New("model: version must not be empty")

// ErrEmptyCoefficients is returned when a model has no coefficients.
var ErrEmptyCoefficients = errors.New("model: coefficients must not be empty")

// ErrNoActiveModel is returned when scoring runs without an active model.
var ErrNoActiveModel = errors.New("model: no active model")

// Model is one health scoring model definition.
type Model struct {
	Version      string    `json:"version"`
	Coefficients []float64 `json:"coefficients"`
	Bias         float64   `json:"bias"`
	Ready        bool      `json:"ready"`
	Active       bool      `json:"active"`
	PublishedAt  time.Time `json:"published_at"`
}

// Score computes the health score for a feature vector.
func (m *Model) Score(features []float64) float64 {
	value := m.Bias
	for i, coef := range m.Coefficients {
		if i < len(features) {
			value += coef * features[i]
		}
	}
	return value
}

// Clone returns an independent copy of the model.
func (m *Model) Clone() *Model {
	coef := make([]float64, len(m.Coefficients))
	copy(coef, m.Coefficients)
	cp := *m
	cp.Coefficients = coef
	return &cp
}

// ActiveSwitcher is implemented by the trend package so the active model is
// switched only when it is safe to score with it.
type ActiveSwitcher interface {
	SetActive(m *Model) error
}

// Manager owns the model registry and the active model.
type Manager struct {
	active   *Model
	models   map[string]*Model
	training *TrainingRun
	store    *store.Store
	switcher ActiveSwitcher
	mu       sync.Mutex
}

// NewManager restores persisted models and wires the active switch hook.
func NewManager(st *store.Store, switcher ActiveSwitcher) *Manager {
	m := &Manager{
		models:   make(map[string]*Model),
		store:    st,
		switcher: switcher,
	}
	if st == nil {
		return m
	}
	records, err := st.LoadModels()
	if err != nil {
		return m
	}
	for _, rec := range records {
		mod := &Model{
			Version:      rec.Version,
			Coefficients: rec.Coefficients,
			Bias:         rec.Bias,
			Ready:        rec.Ready,
			Active:       rec.Active,
			PublishedAt:  rec.PublishedAt,
		}
		m.models[mod.Version] = mod
		if rec.Active {
			m.active = mod
		}
	}
	return m
}

func (m *Manager) persist(mod *Model, active bool) error {
	if m.store == nil {
		return nil
	}
	rec := store.ModelRecord{
		Version:      mod.Version,
		Coefficients: mod.Coefficients,
		Bias:         mod.Bias,
		Ready:        mod.Ready,
		Active:       active,
		PublishedAt:  mod.PublishedAt,
	}
	if err := m.store.SaveModel(rec); err != nil {
		return err
	}
	if active {
		return m.store.MarkModelActive(mod.Version)
	}
	return nil
}
