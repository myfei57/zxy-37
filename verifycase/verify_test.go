package verifycase

import (
	"testing"

	"predmain/internal/quota"
	"predmain/internal/store"
)

// TestPmQuotaRolloverReleasesOldCycle verifies that rolling over a quota
// cycle releases the previous cycle's reservations and restores full capacity.
func TestPmQuotaRolloverReleasesOldCycle(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	qm := quota.NewManager(st)
	if err := qm.SetLimit("line:L", 1000); err != nil {
		t.Fatal(err)
	}
	if err := qm.Reserve("line:L", 300); err != nil {
		t.Fatal(err)
	}
	if _, err := qm.Rollover("line:L"); err != nil {
		t.Fatal(err)
	}
	state, err := qm.State("line:L")
	if err != nil {
		t.Fatal(err)
	}
	if state.Reserved != 0 {
		t.Fatalf("reserved after rollover = %d, want 0", state.Reserved)
	}
	if state.Available != 1000 {
		t.Fatalf("available after rollover = %d, want 1000", state.Available)
	}
}
