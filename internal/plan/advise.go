// Package plan generates maintenance advice from the live trend score and
// persists every recommendation.
package plan

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"predmain/internal/store"
	"predmain/internal/trend"
)

// ErrNoScore is returned when a plan is requested before any trend score.
var ErrNoScore = errors.New("plan: no trend score available")

// TrendSource exposes the live and cached trend scores to the advisor.
type TrendSource interface {
	Current(deviceID string) (trend.Score, bool)
	Snapshot(deviceID string) (trend.Score, bool)
	Recent(deviceID string, n int) []trend.Score
}

// Advisor generates maintenance plan advice.
type Advisor struct {
	trends TrendSource
	store  *store.Store
	mu     sync.Mutex
}

// NewAdvisor creates a plan advisor bound to a trend source.
func NewAdvisor(trends TrendSource, st *store.Store) *Advisor {
	return &Advisor{trends: trends, store: st}
}

// Advise builds the maintenance recommendation from the current trend score.
// It must read the live score so a fresh critical value never produces an
// outdated "healthy" suggestion.
func (a *Advisor) Advise(deviceID string) (Advice, error) {
	score, ok := a.trends.Snapshot(deviceID)
	if !ok {
		return Advice{}, ErrNoScore
	}
	advice := Advice{
		ID:       uuid.NewString(),
		DeviceID: deviceID,
		Urgency:  UrgencyFor(score.Value),
		Action:   ActionFor(score.Value),
		Score:    score.Value,
		At:       time.Now().UTC(),
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil {
		rec := store.PlanRecord{
			ID:        advice.ID,
			DeviceID:  advice.DeviceID,
			Urgency:   advice.Urgency,
			Action:    advice.Action,
			Score:     advice.Score,
			CreatedAt: advice.At,
		}
		if err := a.store.SavePlan(rec); err != nil {
			return Advice{}, err
		}
	}
	return advice, nil
}

// UrgencyFor maps a health score to a plan urgency label.
func UrgencyFor(score float64) string {
	switch {
	case score < 30:
		return "critical"
	case score < 60:
		return "warning"
	default:
		return "healthy"
	}
}

// ActionFor maps a health score to a maintenance action.
func ActionFor(score float64) string {
	switch {
	case score < 30:
		return "立即停机检修，安排轴承更换"
	case score < 60:
		return "本月安排检查，重点关注振动趋势"
	default:
		return "下月例行巡检即可"
	}
}
