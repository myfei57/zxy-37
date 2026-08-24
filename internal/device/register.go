package device

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// LineSource validates the production line a device belongs to.
type LineSource interface {
	ValidateLine(lineID string) error
}

// Hooks carries cross-component callbacks invoked by state transitions.
// They are injected by the runtime wiring so device stays decoupled from the
// feature, trend and alert packages.
type Hooks struct {
	// Windows resets the feature window after calibration.
	Windows WindowResetter
	// Baselines refreshes the trend baseline after calibration.
	Baselines BaselineResetter
	// Alerts is notified when the device recovers.
	Alerts AlertRecovery
}

// WindowResetter resets the feature window of one device.
type WindowResetter interface {
	ResetDevice(deviceID string)
}

// BaselineResetter refreshes the trend baseline of one device.
type BaselineResetter interface {
	ResetBaseline(deviceID string)
}

// AlertRecovery is notified when a device recovers.
type AlertRecovery interface {
	OnDeviceRecovered(deviceID string)
}

// Manager owns the registered devices.
type Manager struct {
	lines   LineSource
	devices map[string]*Device
	hooks   Hooks
	mu      sync.RWMutex
}

// NewManager creates an empty device manager.
func NewManager(lines LineSource) *Manager {
	return &Manager{
		lines:   lines,
		devices: make(map[string]*Device),
	}
}

// AttachHooks wires cross-component callbacks.
func (m *Manager) AttachHooks(hooks Hooks) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hooks = hooks
}

// Register adds a new device to a line and returns it.
func (m *Manager) Register(name, lineID string) (Device, error) {
	if name == "" {
		return Device{}, errors.New("device: name must not be empty")
	}
	if m.lines != nil {
		if err := m.lines.ValidateLine(lineID); err != nil {
			return Device{}, err
		}
	}
	dev := Device{
		ID:           uuid.NewString(),
		Name:         name,
		LineID:       lineID,
		Status:       StatusOnline,
		RegisteredAt: time.Now().UTC(),
	}
	m.mu.Lock()
	m.devices[dev.ID] = &dev
	m.mu.Unlock()
	return dev, nil
}

// Get resolves a device by id.
func (m *Manager) Get(id string) (Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	dev, ok := m.devices[id]
	if !ok {
		return Device{}, ErrUnknownDevice
	}
	return *dev, nil
}

// List returns every device sorted by name.
func (m *Manager) List() []Device {
	m.mu.RLock()
	defer m.mu.RUnlock()
	devices := make([]Device, 0, len(m.devices))
	for _, dev := range m.devices {
		devices = append(devices, *dev)
	}
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].Name < devices[j].Name
	})
	return devices
}

// ListByLine returns the devices attached to one line.
func (m *Manager) ListByLine(lineID string) []Device {
	var devices []Device
	for _, dev := range m.List() {
		if dev.LineID == lineID {
			devices = append(devices, dev)
		}
	}
	return devices
}

// DeviceExists reports whether a device id is registered.
func (m *Manager) DeviceExists(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.devices[id]
	return ok
}

// SetSensor records the sensor bound to a device after attachment.
func (m *Manager) SetSensor(id, sensorID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dev, ok := m.devices[id]
	if !ok {
		return ErrUnknownDevice
	}
	dev.SensorID = sensorID
	return nil
}
