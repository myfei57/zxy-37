package verifycase

import (
	"math"
	"testing"

	"predmain/internal/alert"
	"predmain/internal/model"
	"predmain/internal/store"
)

// TestPmScoreUsesActiveModel verifies that scoring reads the currently active
// model version immediately after a publish.
func TestPmScoreUsesActiveModel(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mm := model.NewManager(st, nil)
	if _, err := mm.Publish("v1", []float64{0.5}, 1); err != nil {
		t.Fatal(err)
	}
	engine := alert.NewEngine(mm, st)
	first, err := engine.Score([]float64{2})
	if err != nil {
		t.Fatal(err)
	}
	if first.Version != "v1" {
		t.Fatalf("initial score used model %s, want v1", first.Version)
	}
	if _, err := mm.Publish("v2", []float64{2.0}, 10); err != nil {
		t.Fatal(err)
	}
	second, err := engine.Score([]float64{2})
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != "v2" {
		t.Fatalf("score after publish used model %s, want v2", second.Version)
	}
	if math.Abs(second.Value-14.0) > 1e-9 {
		t.Fatalf("score value = %.2f, want 14.00", second.Value)
	}
}
