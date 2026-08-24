package trend

import (
	"time"
)

// Baseline is the running statistical baseline of one device trend.
type Baseline struct {
	DeviceID  string    `json:"device_id"`
	Mean      float64   `json:"mean"`
	M2        float64   `json:"m2"`
	Count     float64   `json:"count"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ResetBaseline forgets the baseline of a device after calibration so the new
// sensor response establishes fresh statistics.
func (m *Manager) ResetBaseline(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.baseline, deviceID)
}

// BaselineStats returns the current baseline of a device.
func (m *Manager) BaselineStats(deviceID string) (Baseline, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.baseline[deviceID]
	if !ok {
		return Baseline{}, false
	}
	return *b, true
}
