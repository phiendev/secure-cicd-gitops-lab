package entity

import (
	"errors"
	"strings"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

// FindingStatus is the lifecycle state of a Finding.
type FindingStatus string

const (
	FindingStatusOpen     FindingStatus = "open"
	FindingStatusResolved FindingStatus = "resolved"
)

var (
	ErrEmptyFindingID         = errors.New("finding id is required")
	ErrEmptyFindingTitle      = errors.New("finding title is required")
	ErrEmptyFindingPackage    = errors.New("finding package is required")
	ErrInvalidFindingSeverity = errors.New("finding severity is invalid")
	ErrInvalidFindingStatus   = errors.New("finding status is invalid")
	ErrInvalidFindingTime     = errors.New("finding time is required")
	ErrFindingAlreadyResolved = errors.New("finding is already resolved")
)

// Valid reports whether the status is a supported lifecycle state.
func (s FindingStatus) Valid() bool {
	switch s {
	case FindingStatusOpen, FindingStatusResolved:
		return true
	default:
		return false
	}
}

// Finding is an aggregate root for a security finding produced by a scan.
// Its state can only be changed through domain methods.
type Finding struct {
	id        string
	title     string
	pkg       string
	severity  valueobject.Severity
	status    FindingStatus
	createdAt time.Time
	updatedAt time.Time
}

// NewFinding creates a validated, open finding.
func NewFinding(id, title, pkg string, severity valueobject.Severity, now time.Time) (*Finding, error) {
	id = strings.TrimSpace(id)
	title = strings.TrimSpace(title)
	pkg = strings.TrimSpace(pkg)

	if err := validateFinding(id, title, pkg, severity); err != nil {
		return nil, err
	}
	if now.IsZero() {
		return nil, ErrInvalidFindingTime
	}

	now = now.UTC()
	return &Finding{
		id:        id,
		title:     title,
		pkg:       pkg,
		severity:  severity,
		status:    FindingStatusOpen,
		createdAt: now,
		updatedAt: now,
	}, nil
}

// RehydrateFinding rebuilds a finding from persisted state without emitting new domain events.
func RehydrateFinding(id, title, pkg string, severity valueobject.Severity, status FindingStatus, createdAt, updatedAt time.Time) (*Finding, error) {
	id = strings.TrimSpace(id)
	title = strings.TrimSpace(title)
	pkg = strings.TrimSpace(pkg)

	if err := validateFinding(id, title, pkg, severity); err != nil {
		return nil, err
	}
	if !status.Valid() {
		return nil, ErrInvalidFindingStatus
	}
	if createdAt.IsZero() || updatedAt.IsZero() {
		return nil, ErrInvalidFindingTime
	}

	return &Finding{
		id:        id,
		title:     title,
		pkg:       pkg,
		severity:  severity,
		status:    status,
		createdAt: createdAt.UTC(),
		updatedAt: updatedAt.UTC(),
	}, nil
}

func validateFinding(id, title, pkg string, severity valueobject.Severity) error {
	if id == "" {
		return ErrEmptyFindingID
	}
	if title == "" {
		return ErrEmptyFindingTitle
	}
	if pkg == "" {
		return ErrEmptyFindingPackage
	}
	if !severity.Valid() {
		return ErrInvalidFindingSeverity
	}
	return nil
}

// Resolve marks an open finding as resolved. Resolving twice is a domain error.
func (f *Finding) Resolve(now time.Time) error {
	if f.status == FindingStatusResolved {
		return ErrFindingAlreadyResolved
	}
	if now.IsZero() {
		return ErrInvalidFindingTime
	}
	f.status = FindingStatusResolved
	f.updatedAt = now.UTC()
	return nil
}

func (f *Finding) ID() string                     { return f.id }
func (f *Finding) Title() string                  { return f.title }
func (f *Finding) Package() string                { return f.pkg }
func (f *Finding) Severity() valueobject.Severity { return f.severity }
func (f *Finding) Status() FindingStatus          { return f.status }
func (f *Finding) CreatedAt() time.Time           { return f.createdAt }
func (f *Finding) UpdatedAt() time.Time           { return f.updatedAt }
