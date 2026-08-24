package verifycase

import (
	"testing"
	"time"

	"predmain/internal/device"
	"predmain/internal/feature"
	"predmain/internal/sensor"
	"predmain/internal/store"
)

type lineSource struct{}

func (lineSource) ValidateLine(lineID string) error { return nil }

// TestPmCalibrationResetsFeatureWindow verifies that calibration resets the
// feature window so pre-calibration readings never mix into the new batch.
func TestPmCalibrationResetsFeatureWindow(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dm := device.NewManager(lineSource{})
	sm := sensor.NewManager(dm, st)
	wm := feature.NewWindowManager(sm)
	dm.AttachHooks(device.Hooks{Windows: wm})

	dev, err := dm.Register("d1", "line1")
	if err != nil {
		t.Fatal(err)
	}
	sen, err := sm.Attach(dev.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := dm.SetSensor(dev.ID, sen.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 1; i <= 5; i++ {
		if _, err := sm.Sample(dev.ID, 2.0, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := dm.Calibrate(dev.ID); err != nil {
		t.Fatal(err)
	}
	for i := 6; i <= 10; i++ {
		if _, err := sm.Sample(dev.ID, 8.0, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sm.CompleteCycle(dev.ID); err != nil {
		t.Fatal(err)
	}
	ex := feature.NewExtractor(wm, feature.NewNormalizer(), nil, nil)
	features, err := ex.Extract(dev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if features.Count != 5 {
		t.Fatalf("post-calibration window count = %d, want 5", features.Count)
	}
}
