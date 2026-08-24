package alert

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"predmain/internal/device"
	"predmain/internal/model"
	"predmain/internal/store"
)

// DeviceStateSource exposes device status to the alert engine.
type DeviceStateSource interface {
	Status(id string) (device.Status, error)
}

// Alert is one raised alarm record.
type Alert struct {
	ID       string    `json:"id"`
	DeviceID string    `json:"device_id"`
	RuleID   string    `json:"rule_id"`
	Severity string    `json:"severity"`
	Level    int       `json:"level"`
	RaisedAt time.Time `json:"raised_at"`
	Resolved bool      `json:"resolved"`
}

// Evaluation is the outcome of one alert evaluation.
type Evaluation struct {
	DeviceID   string
	Score      model.ScoreResult
	RuleID     string
	Severity   Severity
	Level      int
	Suppressed bool
	Raised     bool
	At         time.Time
}

// Engine owns rules, suppression, escalation and the raised alarm list.
type Engine struct {
	scorer    Scorer
	devices   DeviceStateSource
	suppress  *Suppressor
	escalator *Escalator
	recover   *RecoverHandler
	rules     map[string]Rule
	alerts    []Alert
	active    *model.Model
	store     *store.Store
	mu        sync.Mutex
}

// NewEngine creates an alert engine bound to a model scorer.
func NewEngine(scorer Scorer, st *store.Store) *Engine {
	suppress := NewSuppressor()
	escalator := NewEscalator()
	var active *model.Model
	if scorer != nil {
		active = scorer.Active()
	}
	return &Engine{
		scorer:    scorer,
		suppress:  suppress,
		escalator: escalator,
		recover:   NewRecoverHandler(suppress, escalator),
		rules:     make(map[string]Rule),
		active:    active,
		store:     st,
	}
}

// SetDevices wires the device state source.
func (e *Engine) SetDevices(source DeviceStateSource) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.devices = source
}

// UpsertRule adds or replaces one alarm rule.
func (e *Engine) UpsertRule(rule Rule) error {
	if rule.ID == "" || rule.DeviceID == "" {
		return ErrInvalidRule
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules[rule.DeviceID] = rule
	return nil
}

// Rules returns every alarm rule.
func (e *Engine) Rules() []Rule {
	e.mu.Lock()
	defer e.mu.Unlock()
	rules := make([]Rule, 0, len(e.rules))
	for _, rule := range e.rules {
		rules = append(rules, rule)
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].DeviceID < rules[j].DeviceID })
	return rules
}

// Evaluate scores a feature batch and decides whether an alarm must be raised
// or suppressed, advancing the escalation level when the condition persists.
func (e *Engine) Evaluate(deviceID string, features []float64) (Evaluation, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.devices != nil {
		if status, err := e.devices.Status(deviceID); err == nil && status == device.StatusMaintenance {
			return Evaluation{DeviceID: deviceID, At: time.Now().UTC()}, nil
		}
	}
	result, err := e.Score(features)
	if err != nil {
		return Evaluation{}, err
	}
	rule, hasRule := e.rules[deviceID]
	if !hasRule {
		rule = Rule{ID: "default", DeviceID: deviceID}
	}
	severity := Classify(result.Value, &rule)
	now := time.Now().UTC()
	evaluation := Evaluation{
		DeviceID: deviceID,
		Score:    result,
		RuleID:   rule.ID,
		Severity: severity,
		At:       now,
	}
	if IsAlarming(severity) {
		evaluation.Suppressed = e.suppress.IsSuppressed(deviceID, rule.ID, now)
		if !evaluation.Suppressed {
			evaluation.Level = e.escalator.Evaluate(deviceID, int(severity), now)
			evaluation.Raised = true
			e.raiseLocked(deviceID, rule, result, severity, evaluation.Level, now)
			if rule.SuppressFor > 0 {
				e.suppress.Suppress(deviceID, rule.ID, now.Add(rule.SuppressFor))
			}
		}
	} else {
		evaluation.Level = e.escalator.Level(deviceID)
	}
	return evaluation, nil
}

func (e *Engine) raiseLocked(deviceID string, rule Rule, result model.ScoreResult, severity Severity, level int, now time.Time) {
	alert := Alert{
		ID:       uuid.NewString(),
		DeviceID: deviceID,
		RuleID:   rule.ID,
		Severity: severity.String(),
		Level:    level,
		RaisedAt: now,
	}
	e.alerts = append(e.alerts, alert)
	if e.store != nil {
		_ = e.store.SaveState("alerts", e.alerts)
	}
}

// Alerts returns every raised alarm, newest first.
func (e *Engine) Alerts() []Alert {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Alert, len(e.alerts))
	copy(out, e.alerts)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Resolve marks every alert of a device as resolved.
func (e *Engine) Resolve(deviceID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := range e.alerts {
		if e.alerts[i].DeviceID == deviceID {
			e.alerts[i].Resolved = true
		}
	}
	if e.store != nil {
		_ = e.store.SaveState("alerts", e.alerts)
	}
}

// Suppressor returns the suppression table (exposed for console reports).
func (e *Engine) Suppressor() *Suppressor {
	return e.suppress
}

// Escalator returns the escalation state (exposed for console reports).
func (e *Engine) Escalator() *Escalator {
	return e.escalator
}
