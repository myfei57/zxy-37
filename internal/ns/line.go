// Package ns models the workshop and production-line namespace that devices,
// sensors and quota scopes belong to.
package ns

import (
	"errors"
	"time"
)

// ErrEmptyName is returned when a workshop or line name is blank.
var ErrEmptyName = errors.New("ns: name must not be empty")

// ErrUnknownLine is returned when a line id cannot be resolved.
var ErrUnknownLine = errors.New("ns: unknown line")

// Line is a production line inside a workshop.
type Line struct {
	ID        string    `json:"id"`
	Workshop  string    `json:"workshop"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Scope returns the quota and audit scope string for this line.
func (l Line) Scope() string {
	return "line:" + l.ID
}

// NewLine builds a line value with the given identity.
func NewLine(id, workshop, name string, at time.Time) (Line, error) {
	if workshop == "" || name == "" {
		return Line{}, ErrEmptyName
	}
	if id == "" {
		return Line{}, errors.New("ns: line id must not be empty")
	}
	return Line{
		ID:        id,
		Workshop:  workshop,
		Name:      name,
		CreatedAt: at,
	}, nil
}

// IsValidName reports whether a workshop or line name can be used.
func IsValidName(name string) bool {
	return name != "" && len(name) <= 64
}
