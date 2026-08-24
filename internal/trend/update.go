package trend

import (
	"sync"

	"predmain/internal/feature"
	"predmain/internal/model"
	"predmain/internal/store"
)

// Manager owns trend scores, window aggregates and the active scoring model.
type Manager struct {
	latest      map[string]Score
	cache       map[string]Score
	history     map[string][]Score
	baseline    map[string]*Baseline
	points      map[string][]feature.Point
	activeModel *model.Model
	aggregator  *feature.Aggregator
	filter      *Filter
	store       *store.Store
	mu          sync.Mutex
}

// NewManager creates a trend manager wired to the aggregator and spike filter.
func NewManager(aggregator *feature.Aggregator, filter *Filter, st *store.Store) *Manager {
	m := &Manager{
		latest:     make(map[string]Score),
		cache:      make(map[string]Score),
		history:    make(map[string][]Score),
		baseline:   make(map[string]*Baseline),
		points:     make(map[string][]feature.Point),
		aggregator: aggregator,
		filter:     filter,
		store:      st,
	}
	if st != nil {
		keys, err := st.StateKeys()
		if err == nil {
			for _, key := range keys {
				if len(key) > len("trend/") && key[:len("trend/")] == "trend/" {
					var rows []feature.Point
					if err := st.LoadState(key, &rows); err == nil {
						m.points[key[len("trend/"):]] = rows
					}
				}
			}
		}
	}
	return m
}

// Refresh runs the window pipeline: aggregate the current device window, apply
// the spike filter and fold the kept point into the trend baseline.
func (m *Manager) Refresh(deviceID string) (feature.Point, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	point, keep, err := m.filter.ProcessWindow(m.aggregator, deviceID)
	if err != nil {
		return point, false, err
	}
	if keep {
		m.observeLocked(deviceID, point)
		m.points[deviceID] = append(m.points[deviceID], point)
		if len(m.points[deviceID]) > 500 {
			m.points[deviceID] = m.points[deviceID][len(m.points[deviceID])-500:]
		}
		if m.store != nil {
			_ = m.store.SaveState("trend/"+deviceID, m.points[deviceID])
		}
	}
	return point, keep, nil
}

func (m *Manager) observeLocked(deviceID string, point feature.Point) {
	b := m.baseline[deviceID]
	if b == nil {
		b = &Baseline{DeviceID: deviceID}
		m.baseline[deviceID] = b
	}
	b.Count++
	delta := point.Mean - b.Mean
	b.Mean += delta / b.Count
	b.M2 += delta * (point.Mean - b.Mean)
	b.UpdatedAt = point.At
}

// Points returns the aggregated window points of a device.
func (m *Manager) Points(deviceID string) []feature.Point {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]feature.Point, 0, len(m.points[deviceID]))
	out = append(out, m.points[deviceID]...)
	return out
}
