package ns

// Registry is a validation facade used by device registration and quota
// scoping so callers only depend on a narrow line interface.
type Registry struct {
	manager *Manager
}

// NewRegistry wraps a namespace manager.
func NewRegistry(manager *Manager) *Registry {
	return &Registry{manager: manager}
}

// ValidateLine returns an error when the line id is unknown.
func (r *Registry) ValidateLine(id string) error {
	_, err := r.manager.Get(id)
	return err
}

// ListLines lists every registered line.
func (r *Registry) ListLines() []Line {
	return r.manager.List()
}

// ScopeFor returns the quota scope of a line.
func (r *Registry) ScopeFor(id string) (string, error) {
	line, err := r.manager.Get(id)
	if err != nil {
		return "", err
	}
	return line.Scope(), nil
}

// Count returns the number of registered lines.
func (r *Registry) Count() int {
	return len(r.manager.List())
}

// Scopes returns the quota scope of every registered line.
func (r *Registry) Scopes() []string {
	lines := r.manager.List()
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, line.Scope())
	}
	return out
}

// ListWorkshops returns the distinct workshop names.
func (r *Registry) ListWorkshops() []string {
	return r.manager.ListWorkshops()
}
