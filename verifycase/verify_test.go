package verifycase

import (
	"testing"
	"time"

	"predmain/internal/plan"
	"predmain/internal/store"
	"predmain/internal/trend"
)

// TestPmPlanUsesCurrentScore verifies that the maintenance plan reads the
// live trend score instead of a cached snapshot from before the update.
func TestPmPlanUsesCurrentScore(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	trendMgr := trend.NewManager(nil, nil, st)
	advisor := plan.NewAdvisor(trendMgr, st)
	now := time.Now().UTC()
	trendMgr.Update("d1", trend.Score{DeviceID: "d1", Value: 80, At: now})
	trendMgr.Update("d1", trend.Score{DeviceID: "d1", Value: 15, At: now.Add(time.Minute)})
	advice, err := advisor.Advise("d1")
	if err != nil {
		t.Fatal(err)
	}
	if advice.Score != 15 {
		t.Fatalf("plan used stale score %.1f, want 15", advice.Score)
	}
	if advice.Urgency != "critical" {
		t.Fatalf("plan urgency %q, want critical", advice.Urgency)
	}
}
