package valueobject

import (
	"errors"
	"strings"
)

// Severity is a value object representing a vulnerability severity level.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

var ErrInvalidSeverity = errors.New("invalid severity")

// ParseSeverity normalizes and validates a raw severity string.
func ParseSeverity(raw string) (Severity, error) {
	s := Severity(strings.ToLower(strings.TrimSpace(raw)))
	if !s.Valid() {
		return "", ErrInvalidSeverity
	}
	return s, nil
}

// Valid reports whether the severity is one of the supported levels.
func (s Severity) Valid() bool {
	switch s {
	case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo:
		return true
	default:
		return false
	}
}

// Rank returns a comparable weight: critical > high > medium > low > info.
func (s Severity) Rank() int {
	switch s {
	case SeverityCritical:
		return 4
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 1
	case SeverityInfo:
		return 0
	default:
		return -1
	}
}

// IsAtLeast reports whether s is at or above min.
func (s Severity) IsAtLeast(min Severity) bool {
	return s.Rank() >= min.Rank()
}
