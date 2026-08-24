package trend

import "time"

// Score is one health score observed for a device.
type Score struct {
	DeviceID string    `json:"device_id"`
	Value    float64   `json:"value"`
	Version  string    `json:"version"`
	At       time.Time `json:"at"`
}

// Update records a new health score as the live current value and refreshes
// the snapshot cache used for trend pages.
func (m *Manager) Update(deviceID string, score Score) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latest[deviceID] = score
	if _, ok := m.cache[deviceID]; !ok {
		m.cache[deviceID] = score
	}
	m.history[deviceID] = append(m.history[deviceID], score)
	if len(m.history[deviceID]) > 500 {
		m.history[deviceID] = m.history[deviceID][len(m.history[deviceID])-500:]
	}
}

// Current returns the live current score of a device.
func (m *Manager) Current(deviceID string) (Score, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	score, ok := m.latest[deviceID]
	return score, ok
}

// Snapshot returns the cached score snapshot of a device.
func (m *Manager) Snapshot(deviceID string) (Score, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	score, ok := m.cache[deviceID]
	return score, ok
}

// History returns the full score history of a device.
func (m *Manager) History(deviceID string) []Score {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Score, 0, len(m.history[deviceID]))
	out = append(out, m.history[deviceID]...)
	return out
}

// Recent returns the last n scores of a device.
func (m *Manager) Recent(deviceID string, n int) []Score {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := m.history[deviceID]
	if len(rows) <= n {
		out := make([]Score, len(rows))
		copy(out, rows)
		return out
	}
	out := make([]Score, n)
	copy(out, rows[len(rows)-n:])
	return out
}
