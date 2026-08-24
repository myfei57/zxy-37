package verifycase

import (
	"math"
	"testing"
	"time"

	"predmain/internal/feature"
	"predmain/internal/sensor"
	"predmain/internal/store"
)

type deviceSource struct{}

func (deviceSource) DeviceExists(deviceID string) bool { return true }

// TestPmFeatureWindowUsesCurrentCycle verifies that the feature window
// follows the latest completed sampling cycle instead of lagging one cycle.
func TestPmFeatureWindowUsesCurrentCycle(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := sensor.NewManager(deviceSource{}, st)
	if _, err := mgr.Attach("d1", 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 1; i <= 10; i++ {
		if _, err := mgr.Sample("d1", float64(i), now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.CompleteCycle("d1"); err != nil {
		t.Fatal(err)
	}
	wm := feature.NewWindowManager(mgr)
	ex := feature.NewExtractor(wm, feature.NewNormalizer(), nil, nil)
	first, err := ex.Extract("d1")
	if err != nil {
		t.Fatal(err)
	}
	for i := 20; i <= 29; i++ {
		if _, err := mgr.Sample("d1", float64(i), now.Add(time.Duration(i+100)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.CompleteCycle("d1"); err != nil {
		t.Fatal(err)
	}
	second, err := ex.Extract("d1")
	if err != nil {
		t.Fatal(err)
	}
	if second.Window != 2 {
		t.Fatalf("window aligned to cycle %d, want 2", second.Window)
	}
	want := math.Sqrt(608.5)
	if math.Abs(second.RMS-want) > 0.05 {
		t.Fatalf("RMS after new cycle = %.3f, want %.3f (previous cycle RMS %.3f)", second.RMS, want, first.RMS)
	}
}
