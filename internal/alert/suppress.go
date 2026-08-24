package alert

import (
	"sync"
	"time"
)

// Suppressor keeps per-rule suppression windows so a repeated alarm for the
// same condition does not fire too often.
type Suppressor struct {
	entries map[string]map[string]time.Time // rule id -> device id -> until
	mu      sync.Mutex
}

// NewSuppressor creates an empty suppressor.
func NewSuppressor() *Suppressor {
	return &Suppressor{entries: make(map[string]map[string]time.Time)}
}

// Suppress marks a device/rule pair as suppressed until the given time.
func (s *Suppressor) Suppress(deviceID, ruleID string, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries[ruleID] == nil {
		s.entries[ruleID] = make(map[string]time.Time)
	}
	s.entries[ruleID][deviceID] = until
}

// IsSuppressed reports whether the device/rule pair is inside its suppression
// window.
func (s *Suppressor) IsSuppressed(deviceID, ruleID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	until, ok := s.entries[ruleID][deviceID]
	if !ok {
		return false
	}
	if now.After(until) {
		delete(s.entries[ruleID], deviceID)
		return false
	}
	return true
}

// ClearDevice removes every suppression entry of one device across all rules,
// called when the device recovers so a genuine new alarm can fire again.
func (s *Suppressor) ClearDevice(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ruleID, devices := range s.entries {
		delete(devices, deviceID)
		if len(devices) == 0 {
			delete(s.entries, ruleID)
		}
	}
}

// Snapshot returns the suppressed rules of one device.
func (s *Suppressor) Snapshot(deviceID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var rules []string
	for ruleID, devices := range s.entries {
		if _, ok := devices[deviceID]; ok {
			rules = append(rules, ruleID)
		}
	}
	return rules
}

// Count returns the number of active suppression entries.
func (s *Suppressor) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, devices := range s.entries {
		count += len(devices)
	}
	return count
}
