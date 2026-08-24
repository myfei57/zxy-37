package verifycase

import (
	"testing"

	"predmain/internal/model"
	"predmain/internal/store"
	"predmain/internal/trend"
)

// TestPmActiveModelSwitchedAfterTrain verifies that the active model is only
// replaced after a retraining run completes, never while it is still running.
func TestPmActiveModelSwitchedAfterTrain(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	trendMgr := trend.NewManager(nil, nil, st)
	mm := model.NewManager(st, trendMgr)
	if _, err := mm.Publish("v1", []float64{0.5}, 1); err != nil {
		t.Fatal(err)
	}
	if trendMgr.ActiveVersion() != "v1" {
		t.Fatalf("active model = %q, want v1", trendMgr.ActiveVersion())
	}
	run, err := mm.StartRetrain("v2", []float64{1.0}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if trendMgr.ActiveVersion() != "v1" {
		t.Fatalf("active model switched to %q while retraining, want v1", trendMgr.ActiveVersion())
	}
	if err := mm.CompleteRetrain(run); err != nil {
		t.Fatal(err)
	}
	if trendMgr.ActiveVersion() != "v2" {
		t.Fatalf("active model after training = %q, want v2", trendMgr.ActiveVersion())
	}
}
