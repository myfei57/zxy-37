package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrTrainingInProgress is returned when a retraining run is already active.
var ErrTrainingInProgress = errors.New("model: retraining already in progress")

// ErrRunMismatch is returned when completing a run the manager does not own.
var ErrRunMismatch = errors.New("model: training run mismatch")

// TrainingRun is one retraining session. The model is not ready until the run
// completes, and the active model must never be replaced before that moment.
type TrainingRun struct {
	ID        string    `json:"id"`
	Model     *Model    `json:"model"`
	Done      bool      `json:"done"`
	StartedAt time.Time `json:"started_at"`
}

// StartRetrain begins a retraining run. The candidate model is registered as
// training-only and stays out of scoring until CompleteRetrain is called.
func (m *Manager) StartRetrain(version string, coef []float64, bias float64) (*TrainingRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.training != nil && !m.training.Done {
		return nil, ErrTrainingInProgress
	}
	if version == "" {
		return nil, ErrEmptyVersion
	}
	if len(coef) == 0 {
		return nil, ErrEmptyCoefficients
	}
	candidate := &Model{
		Version:      version,
		Coefficients: append([]float64(nil), coef...),
		Bias:         bias,
		Ready:        false,
		PublishedAt:  time.Now().UTC(),
	}
	run := &TrainingRun{
		ID:        uuid.NewString(),
		Model:     candidate,
		StartedAt: time.Now().UTC(),
	}
	m.models[version] = candidate
	m.training = run
	return run, nil
}

// CompleteRetrain finishes a training run: the candidate becomes ready and
// only then switches the active model used by the trend.
func (m *Manager) CompleteRetrain(run *TrainingRun) error {
	m.mu.Lock()
	if m.training != run {
		m.mu.Unlock()
		return ErrRunMismatch
	}
	run.Model.Ready = true
	run.Model.Active = true
	run.Done = true
	m.training = nil
	// Promote the completed candidate to the active scoring model in-memory so
	// Active()/Score() read the new version immediately, mirroring Publish.
	m.active = run.Model
	m.mu.Unlock()
	if err := m.persist(run.Model, true); err != nil {
		return err
	}
	if m.switcher != nil {
		return m.switcher.SetActive(run.Model)
	}
	return nil
}

// Training returns the in-progress retraining run, if any.
func (m *Manager) Training() *TrainingRun {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.training == nil || m.training.Done {
		return nil
	}
	return m.training
}
