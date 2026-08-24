package sensor

// SwitchRate changes the sampling rate of a device and immediately applies the
// new rate to the current sampling cycle so feature windows parse the correct
// time span after the switch.
func (m *Manager) SwitchRate(deviceID string, rate float64) error {
	if rate <= 0 {
		return ErrInvalidRate
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sensors[deviceID]
	if !ok {
		return ErrNoSensor
	}
	s.Rate = rate
	// Propagate the new rate to the sampling cycle so feature windows parse
	// the correct time span after the switch instead of the stale attach rate.
	if st, ok := m.cycles[deviceID]; ok {
		st.rate = rate
	}
	return nil
}
