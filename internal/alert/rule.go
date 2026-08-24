// Package alert evaluates health scores against rules, raises and escalates
// alarms, and coordinates suppression and escalation state with device
// recovery.
package alert

import (
	"errors"
	"time"
)

// ErrInvalidRule is returned when a rule lacks its identity fields.
var ErrInvalidRule = errors.New("alert: rule id and device id are required")

// Rule is one alarm rule bound to a device.
type Rule struct {
	ID          string        `json:"id"`
	DeviceID    string        `json:"device_id"`
	Metric      string        `json:"metric"`
	High        float64       `json:"high"`
	Critical    float64       `json:"critical"`
	SuppressFor time.Duration `json:"suppress_for"`
}

// Severity ranks an evaluation result.
type Severity int

const (
	// SeverityNormal means the score stays in the healthy band.
	SeverityNormal Severity = iota
	// SeverityWarning means the score crossed the high threshold.
	SeverityWarning
	// SeverityCritical means the score crossed the critical threshold.
	SeverityCritical
)

// String returns the severity label.
func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "warning"
	case SeverityCritical:
		return "critical"
	default:
		return "normal"
	}
}

// Classify maps a health score to a severity using the rule thresholds.
func Classify(value float64, rule *Rule) Severity {
	if rule == nil {
		if value < 30 {
			return SeverityCritical
		}
		if value < 60 {
			return SeverityWarning
		}
		return SeverityNormal
	}
	if value < rule.Critical {
		return SeverityCritical
	}
	if value < rule.High {
		return SeverityWarning
	}
	return SeverityNormal
}

// IsAlarming reports whether a severity should raise an alarm.
func IsAlarming(severity Severity) bool {
	return severity >= SeverityWarning
}
