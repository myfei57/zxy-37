package alert

// RecoverHandler coordinates alert state after a device recovers: suppression
// entries are cleared and the escalation timer is reset so a later genuine
// alarm starts from the beginning.
type RecoverHandler struct {
	suppress  *Suppressor
	escalator *Escalator
}

// NewRecoverHandler wires a recovery handler to the suppressor and escalator.
func NewRecoverHandler(suppress *Suppressor, escalator *Escalator) *RecoverHandler {
	return &RecoverHandler{suppress: suppress, escalator: escalator}
}

// OnDeviceRecovered resets every alert state of a recovered device.
func (h *RecoverHandler) OnDeviceRecovered(deviceID string) {
	h.suppress.ClearDevice(deviceID)
	h.escalator.Reset(deviceID)
}

// OnDeviceRecovered delegates to the recovery handler so the engine can be
// wired as the device manager alert hook.
func (e *Engine) OnDeviceRecovered(deviceID string) {
	e.recover.OnDeviceRecovered(deviceID)
}
