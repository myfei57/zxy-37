package verifycase

import (
	"testing"
	"time"

	"predmain/internal/alert"
	"predmain/internal/device"
)

type lineSource struct{}

func (lineSource) ValidateLine(lineID string) error { return nil }

// TestPmSuppressionClearedOnRecover verifies that recovery clears every
// suppression entry so a later genuine alarm can fire again.
func TestPmSuppressionClearedOnRecover(t *testing.T) {
	dm := device.NewManager(lineSource{})
	dev, err := dm.Register("d1", "line1")
	if err != nil {
		t.Fatal(err)
	}
	if err := dm.SetSensor(dev.ID, "s1"); err != nil {
		t.Fatal(err)
	}
	supp := alert.NewSuppressor()
	esc := alert.NewEscalator()
	handler := alert.NewRecoverHandler(supp, esc)
	dm.AttachHooks(device.Hooks{Alerts: handler})

	now := time.Now().UTC()
	supp.Suppress(dev.ID, "vib-high", now.Add(time.Hour))
	supp.Suppress(dev.ID, "temp-high", now.Add(time.Hour))
	if err := dm.Recover(dev.ID); err != nil {
		t.Fatal(err)
	}
	if supp.IsSuppressed(dev.ID, "vib-high", now) {
		t.Fatal("vib-high suppression survived recovery")
	}
	if supp.IsSuppressed(dev.ID, "temp-high", now) {
		t.Fatal("temp-high suppression survived recovery")
	}
}
