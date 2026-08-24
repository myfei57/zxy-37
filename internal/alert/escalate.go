package alert

import (
	"sync"
	"time"
)

// EscState is the escalation timer state of one device.
type EscState struct {
	Level     int
	StartedAt time.Time
	Active    bool
}

// Escalator advances the alarm level of a device while the condition persists.
type Escalator struct {
	state      map[string]EscState
	thresholds []time.Duration
	mu         sync.Mutex
}

// NewEscalator creates an escalator with the default one/two minute steps.
func NewEscalator() *Escalator {
	return NewEscalatorWith(time.Minute, 2*time.Minute)
}

// NewEscalatorWith creates an escalator with explicit level step durations.
func NewEscalatorWith(steps ...time.Duration) *Escalator {
	return &Escalator{
		state:      make(map[string]EscState),
		thresholds: append([]time.Duration(nil), steps...),
	}
}

// Evaluate advances the level of a device given its current severity. A fresh
// condition starts at level one; longer persistence climbs the steps.
func (e *Escalator) Evaluate(deviceID string, severity int, now time.Time) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.state[deviceID]
	if severity < int(SeverityWarning) {
		return st.Level
	}
	if !st.Active {
		st = EscState{Level: 1, StartedAt: now, Active: true}
	} else {
		elapsed := now.Sub(st.StartedAt)
		level := 1
		for i, threshold := range e.thresholds {
			if elapsed >= threshold {
				level = i + 2
			}
		}
		st.Level = level
	}
	e.state[deviceID] = st
	return st.Level
}

// Reset clears the escalation timer of a device after recovery, so the next
// alarm starts escalating from scratch.
func (e *Escalator) Reset(deviceID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.state[deviceID]
	st.Level = 0
	e.state[deviceID] = st
}

// Level returns the current escalation level of a device.
func (e *Escalator) Level(deviceID string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state[deviceID].Level
}
