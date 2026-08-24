package device

// Recover moves a device back to online after repair and notifies the alert
// engine so suppression entries and escalation timers are cleared for this
// device. A later genuine alarm must then be able to fire again.
func (m *Manager) Recover(id string) error {
	m.mu.Lock()
	dev, ok := m.devices[id]
	if !ok {
		m.mu.Unlock()
		return ErrUnknownDevice
	}
	dev.Status = StatusOnline
	hooks := m.hooks
	m.mu.Unlock()

	if hooks.Alerts != nil {
		hooks.Alerts.OnDeviceRecovered(dev.SensorID)
	}
	return nil
}
