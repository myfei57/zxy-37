package sensor

import "time"

// CycleInfo describes the latest completed sampling cycle of a device.
type CycleInfo struct {
	DeviceID string
	Number   int
	Boundary time.Time
	Rate     float64
}

// CompleteCycle closes the current sampling cycle: the cycle that has been
// receiving samples becomes the latest completed cycle and the feature window
// must align to it from now on.
func (m *Manager) CompleteCycle(deviceID string) (CycleInfo, error) {
	m.mu.Lock()
	st, ok := m.cycles[deviceID]
	if !ok {
		m.mu.Unlock()
		return CycleInfo{}, ErrNoSensor
	}
	firstCompletion := st.completed == 0
	st.completed = st.current
	if firstCompletion {
		st.completedAt = time.Now().UTC()
	}
	m.mu.Unlock()

	return CycleInfo{
		DeviceID: deviceID,
		Number:   st.completed,
		Boundary: st.completedAt,
		Rate:     st.rate,
	}, nil
}

// CurrentCycle returns the latest completed sampling cycle, which defines the
// current feature window boundary.
func (m *Manager) CurrentCycle(deviceID string) CycleInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.cycles[deviceID]
	if !ok {
		return CycleInfo{DeviceID: deviceID}
	}
	return CycleInfo{
		DeviceID: deviceID,
		Number:   st.completed,
		Boundary: st.completedAt,
		Rate:     st.rate,
	}
}
