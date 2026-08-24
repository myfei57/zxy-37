package device

import "time"

// Calibrate performs a device calibration: it records the calibration
// timestamp, resets the feature window so pre-calibration readings cannot mix
// into the next batch, and refreshes the trend baseline for the new sensor
// response.
func (m *Manager) Calibrate(id string) error {
	m.mu.Lock()
	dev, ok := m.devices[id]
	if !ok {
		m.mu.Unlock()
		return ErrUnknownDevice
	}
	dev.CalibratedAt = time.Now().UTC()
	dev.CalibrationSeq++
	hooks := m.hooks
	m.mu.Unlock()

	if hooks.Windows != nil {
		hooks.Windows.ResetDevice(dev.SensorID)
	}
	if hooks.Baselines != nil {
		hooks.Baselines.ResetBaseline(id)
	}
	return nil
}
