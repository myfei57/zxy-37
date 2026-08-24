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

// TestPmWindowParsesCurrentRate verifies that the feature window parses
// readings with the sampling rate in effect after a rate switch.
func TestPmWindowParsesCurrentRate(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := sensor.NewManager(deviceSource{}, st)
	if _, err := mgr.Attach("d1", 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 0; i < 10; i++ {
		if _, err := mgr.Sample("d1", 5.0, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.CompleteCycle("d1"); err != nil {
		t.Fatal(err)
	}
	if err := mgr.SwitchRate("d1", 10); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		if _, err := mgr.Sample("d1", 5.0+float64(i%10), now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.CompleteCycle("d1"); err != nil {
		t.Fatal(err)
	}
	wm := feature.NewWindowManager(mgr)
	ex := feature.NewExtractor(wm, feature.NewNormalizer(), nil, nil)
	features, err := ex.Extract("d1")
	if err != nil {
		t.Fatal(err)
	}
	if features.SampleRate != 10 {
		t.Fatalf("window parsed with rate %.0f, want 10", features.SampleRate)
	}
	if features.Count != 100 {
		t.Fatalf("window count %d, want 100", features.Count)
	}
	if math.Abs(features.SpanSeconds-10.0) > 1e-9 {
		t.Fatalf("window span %.2f s, want 10 s", features.SpanSeconds)
	}
}
