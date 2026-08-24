package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"time"
)

// AuditRecord is one persisted audit event.
type AuditRecord struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	DeviceID string    `json:"device_id,omitempty"`
	Detail   string    `json:"detail"`
	At       time.Time `json:"at"`
}

// AppendAudit appends one audit event to the JSONL audit file.
func (s *Store) AppendAudit(rec AuditRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return s.appendLine(s.path("records", "audit.jsonl"), data)
}

// LoadAudit reads every persisted audit event.
func (s *Store) LoadAudit() ([]AuditRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(s.path("records", "audit.jsonl"))
	if err != nil {
		if os.IsNotExist(err) {
			return []AuditRecord{}, nil
		}
		return nil, err
	}
	defer f.Close()
	var rows []AuditRecord
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var rec AuditRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			continue
		}
		rows = append(rows, rec)
	}
	return rows, scanner.Err()
}

// ErrCorruptAudit is returned when a persisted audit line cannot be decoded.
var ErrCorruptAudit = errors.New("store: corrupt audit line")
