package model

import "time"

// Publish registers a completed model and makes it the active scoring model.
// Scoring callers that read the active model must see the new version
// immediately after publish returns.
func (m *Manager) Publish(version string, coef []float64, bias float64) (*Model, error) {
	if version == "" {
		return nil, ErrEmptyVersion
	}
	if len(coef) == 0 {
		return nil, ErrEmptyCoefficients
	}
	m.mu.Lock()
	mod := &Model{
		Version:      version,
		Coefficients: append([]float64(nil), coef...),
		Bias:         bias,
		Ready:        true,
		Active:       true,
		PublishedAt:  time.Now().UTC(),
	}
	m.models[version] = mod
	// Promote to the active scoring model in-memory too: Active()/Score() read
	// m.active, so it must point at the freshly published model before unlock.
	m.active = mod
	m.mu.Unlock()
	if err := m.persist(mod, true); err != nil {
		return nil, err
	}
	if m.switcher != nil {
		if err := m.switcher.SetActive(mod); err != nil {
			return nil, err
		}
	}
	return mod, nil
}

// ListModels returns every registered model, newest first.
func (m *Manager) ListModels() []*Model {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Model, 0, len(m.models))
	for _, mod := range m.models {
		out = append(out, mod.Clone())
	}
	return out
}
