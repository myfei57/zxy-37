package device

// SetStatus transitions a device into the given state.
func (m *Manager) SetStatus(id string, status Status) error {
	if status == "" {
		return ErrInvalidStatus
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	dev, ok := m.devices[id]
	if !ok {
		return ErrUnknownDevice
	}
	dev.Status = status
	return nil
}

// Status returns the current state of a device.
func (m *Manager) Status(id string) (Status, error) {
	dev, err := m.Get(id)
	if err != nil {
		return "", err
	}
	return dev.Status, nil
}

// MarkAlert flags a device as alert after an alarm is raised.
func (m *Manager) MarkAlert(id string) error {
	return m.SetStatus(id, StatusAlert)
}
