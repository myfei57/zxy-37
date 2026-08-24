package verifycase

import (
	"testing"
	"time"

	"predmain/internal/feature"
	"predmain/internal/sensor"
	"predmain/internal/store"
	"predmain/internal/trend"
)

type deviceSource struct{}

func (deviceSource) DeviceExists(deviceID string) bool { return true }

// TestPmSpikeFilterAfterAggregate verifies that the spike filter runs after
// the window aggregation so a genuine transient shock stays visible.
func TestPmSpikeFilterAfterAggregate(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := sensor.NewManager(deviceSource{}, st)
	if _, err := mgr.Attach("d1", 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 0; i < 9; i++ {
		if _, err := mgr.Sample("d1", 10, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.Sample("d1", 500, now.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.CompleteCycle("d1"); err != nil {
		t.Fatal(err)
	}
	wm := feature.NewWindowManager(mgr)
	agg := feature.NewAggregator(wm)
	filter := trend.NewFilter(3)
	point, keep, err := filter.ProcessWindow(agg, "d1")
	if err != nil {
		t.Fatal(err)
	}
	if !keep {
		t.Fatal("window with a genuine shock was dropped")
	}
	if point.Peak != 500 {
		t.Fatalf("trend peak = %.1f, want 500 (shock removed before aggregation)", point.Peak)
	}
	if point.SpikeCount != 1 {
		t.Fatalf("spike count = %d, want 1", point.SpikeCount)
	}
}
