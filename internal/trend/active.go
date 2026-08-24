package trend

import (
	"errors"

	"predmain/internal/model"
)

// ErrModelNotReady is returned when the active switch happens before a
// retraining run completes.
var ErrModelNotReady = errors.New("trend: model is not ready")

// SetActive switches the model used by trend scoring. The switch is only
// allowed for a completed model so a half-trained model never scores.
func (m *Manager) SetActive(mod *model.Model) error {
	if mod == nil {
		return ErrModelNotReady
	}
	if !mod.Ready {
		return ErrModelNotReady
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeModel = mod
	return nil
}

// ActiveVersion returns the version label of the active trend model.
func (m *Manager) ActiveVersion() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activeModel == nil {
		return ""
	}
	return m.activeModel.Version
}
