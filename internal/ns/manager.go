package ns

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Manager owns the workshop/line namespace and hands out stable line ids.
type Manager struct {
	lines map[string]*Line // id -> line
	byKey map[string]string
	mu    sync.RWMutex
}

// NewManager creates an empty namespace manager.
func NewManager() *Manager {
	return &Manager{
		lines: make(map[string]*Line),
		byKey: make(map[string]string),
	}
}

// RegisterLine creates a new line in the given workshop.
func (m *Manager) RegisterLine(workshop, name string) (Line, error) {
	if !IsValidName(workshop) || !IsValidName(name) {
		return Line{}, ErrEmptyName
	}
	key := workshop + "/" + name
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.byKey[key]; ok {
		return *m.lines[id], nil
	}
	line, err := NewLine(uuid.NewString(), workshop, name, time.Now().UTC())
	if err != nil {
		return Line{}, err
	}
	m.lines[line.ID] = &line
	m.byKey[key] = line.ID
	return line, nil
}

// Ensure returns the line for workshop/name, creating it when missing.
func (m *Manager) Ensure(workshop, name string) (Line, error) {
	return m.RegisterLine(workshop, name)
}

// Get resolves a line by id.
func (m *Manager) Get(id string) (Line, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	line, ok := m.lines[id]
	if !ok {
		return Line{}, ErrUnknownLine
	}
	return *line, nil
}

// List returns every line sorted by workshop then name.
func (m *Manager) List() []Line {
	m.mu.RLock()
	defer m.mu.RUnlock()
	lines := make([]Line, 0, len(m.lines))
	for _, line := range m.lines {
		lines = append(lines, *line)
	}
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].Workshop != lines[j].Workshop {
			return lines[i].Workshop < lines[j].Workshop
		}
		return lines[i].Name < lines[j].Name
	})
	return lines
}

// ListWorkshops returns the distinct workshop names.
func (m *Manager) ListWorkshops() []string {
	seen := make(map[string]struct{})
	for _, line := range m.List() {
		seen[line.Workshop] = struct{}{}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
