// Package feature extracts RMS, peak and normalized features from raw sensor
// windows and keeps the window aligned with the sampling cycle boundary.
package feature

import (
	"sync"
	"time"

	"predmain/internal/sensor"
)

// WindowState is the feature window of one device: it covers exactly one
// sampling cycle and parses readings with the cycle's sampling rate.
type WindowState struct {
	DeviceID string
	Cycle    int
	Boundary time.Time
	Rate     float64
	Readings []sensor.Reading
}

// WindowManager tracks the feature window of every device.
type WindowManager struct {
	cycles   *sensor.Manager
	byDevice map[string]WindowState
	base     map[string]int // authoritative calibration watermark
	cache    map[string]int // watermark cache used by extraction
	mu       sync.Mutex
}

// NewWindowManager creates a window manager bound to a sampling manager.
func NewWindowManager(cycles *sensor.Manager) *WindowManager {
	return &WindowManager{
		cycles:   cycles,
		byDevice: make(map[string]WindowState),
		base:     make(map[string]int),
		cache:    make(map[string]int),
	}
}

// Sync aligns the device window with the latest completed sampling cycle. The
// window advances when the cycle number changes or a newer boundary is
// observed, and reloads the readings of the aligned cycle.
func (w *WindowManager) Sync(deviceID string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	info := w.cycles.CurrentCycle(deviceID)
	state := w.byDevice[deviceID]
	// Advance on a newer cycle number (authoritative) or, as a fallback, on a
	// newer boundary. Relying on the boundary alone left the window stuck on the
	// first completed cycle: CompleteCycle stamps the boundary once, so later
	// cycles never looked "newer" and the window lagged one cycle behind.
	if info.Number > state.Cycle || info.Boundary.After(state.Boundary) {
		readings, err := w.cycles.Readings(deviceID, info.Number)
		if err != nil {
			return err
		}
		state.Cycle = info.Number
		state.Boundary = info.Boundary
		state.Rate = info.Rate
		state.Readings = readings
		w.byDevice[deviceID] = state
	}
	return nil
}

// Window returns the current window state of a device.
func (w *WindowManager) Window(deviceID string) (WindowState, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.byDevice[deviceID], nil
}

// ResetDevice resets the feature window after a device calibration: the
// extraction watermark moves to the latest persisted sequence number so
// pre-calibration readings cannot mix into the next feature batch.
func (w *WindowManager) ResetDevice(deviceID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	last, err := w.cycles.LastSeq(deviceID)
	if err != nil {
		last = 0
	}
	w.base[deviceID] = last
	w.cache[deviceID] = last
	delete(w.byDevice, deviceID)
}

// Watermark returns the calibration watermark used by extraction.
func (w *WindowManager) Watermark(deviceID string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.cache[deviceID]
}
