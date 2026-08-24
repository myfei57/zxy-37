package alert

import (
	"time"

	"predmain/internal/model"
)

// Scorer exposes the active health model to the alert engine.
type Scorer interface {
	Active() *model.Model
}

// Score computes the health score with the currently active model. The
// active model is looked up on every call so a freshly published model takes
// effect immediately.
func (e *Engine) Score(features []float64) (model.ScoreResult, error) {
	if e.scorer == nil {
		active := e.active
		if active == nil {
			return model.ScoreResult{}, model.ErrNoActiveModel
		}
		return model.ScoreResult{
			Version: active.Version,
			Value:   active.Score(features),
			At:      time.Now().UTC(),
		}, nil
	}
	active := e.scorer.Active()
	if active == nil {
		return model.ScoreResult{}, model.ErrNoActiveModel
	}
	return model.ScoreResult{
		Version: active.Version,
		Value:   active.Score(features),
		At:      time.Now().UTC(),
	}, nil
}

// Status reports the model snapshot the engine was built with (used by the
// console status endpoint).
func (e *Engine) Status() map[string]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	version := "none"
	if e.active != nil {
		version = e.active.Version
	}
	return map[string]string{"active_version": version}
}
