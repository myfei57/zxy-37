package verifycase

import (
	"testing"
	"time"

	"predmain/internal/alert"
)

// TestPmEscalationResetOnRecover verifies that recovery resets the escalation
// timer so a later alarm starts escalating from scratch.
func TestPmEscalationResetOnRecover(t *testing.T) {
	esc := alert.NewEscalatorWith(30*time.Second, 60*time.Second)
	handler := alert.NewRecoverHandler(alert.NewSuppressor(), esc)
	t0 := time.Now().UTC()
	first := esc.Evaluate("d1", 1, t0)
	if first != 1 {
		t.Fatalf("first alarm level = %d, want 1", first)
	}
	handler.OnDeviceRecovered("d1")
	second := esc.Evaluate("d1", 1, t0.Add(90*time.Second))
	if second != 1 {
		t.Fatalf("alarm after recovery escalated to level %d, want fresh level 1", second)
	}
}
