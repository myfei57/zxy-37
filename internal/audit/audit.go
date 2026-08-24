// Package audit records sampling, scoring, alarm and maintenance events with
// the file store so every state transition is traceable.
package audit

import (
	"time"

	"github.com/google/uuid"

	"predmain/internal/store"
)

// Recorder appends audit events to the store.
type Recorder struct {
	store *store.Store
}

// NewRecorder creates an audit recorder.
func NewRecorder(st *store.Store) *Recorder {
	return &Recorder{store: st}
}

// Record appends one audit event.
func (r *Recorder) Record(kind, deviceID, detail string) error {
	if r.store == nil {
		return nil
	}
	return r.store.AppendAudit(store.AuditRecord{
		ID:       uuid.NewString(),
		Kind:     kind,
		DeviceID: deviceID,
		Detail:   detail,
		At:       time.Now().UTC(),
	})
}

// List returns every audit event.
func (r *Recorder) List() []store.AuditRecord {
	if r.store == nil {
		return nil
	}
	rows, err := r.store.LoadAudit()
	if err != nil {
		return nil
	}
	return rows
}

// ByDevice returns the audit events of one device.
func (r *Recorder) ByDevice(deviceID string) []store.AuditRecord {
	rows := r.List()
	out := make([]store.AuditRecord, 0, len(rows))
	for _, row := range rows {
		if row.DeviceID == deviceID {
			out = append(out, row)
		}
	}
	return out
}

// Recent returns the last n audit events overall.
func (r *Recorder) Recent(n int) []store.AuditRecord {
	rows := r.List()
	if n <= 0 || n >= len(rows) {
		return rows
	}
	out := make([]store.AuditRecord, n)
	copy(out, rows[len(rows)-n:])
	return out
}
