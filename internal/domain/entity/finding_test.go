package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestNewFinding(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	got, err := entity.NewFinding(
		" finding-1 ",
		" SQL injection in login endpoint ",
		" github.com/acme/api ",
		valueobject.SeverityHigh,
		now,
	)
	if err != nil {
		t.Fatalf("NewFinding() error = %v", err)
	}

	if got.ID() != "finding-1" {
		t.Errorf("ID() = %q, want %q", got.ID(), "finding-1")
	}
	if got.Title() != "SQL injection in login endpoint" {
		t.Errorf("Title() = %q", got.Title())
	}
	if got.Package() != "github.com/acme/api" {
		t.Errorf("Package() = %q", got.Package())
	}
	if got.Severity() != valueobject.SeverityHigh {
		t.Errorf("Severity() = %q", got.Severity())
	}
	if got.Status() != entity.FindingStatusOpen {
		t.Errorf("Status() = %q, want %q", got.Status(), entity.FindingStatusOpen)
	}
	if !got.CreatedAt().Equal(now) || !got.UpdatedAt().Equal(now) {
		t.Errorf("timestamps = %v / %v, want %v", got.CreatedAt(), got.UpdatedAt(), now)
	}
}

func TestNewFindingValidation(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		id       string
		title    string
		pkg      string
		severity valueobject.Severity
		wantErr  error
	}{
		{"missing id", "", "title", "pkg", valueobject.SeverityHigh, entity.ErrEmptyFindingID},
		{"missing title", "id", " ", "pkg", valueobject.SeverityHigh, entity.ErrEmptyFindingTitle},
		{"missing package", "id", "title", "", valueobject.SeverityHigh, entity.ErrEmptyFindingPackage},
		{"invalid severity", "id", "title", "pkg", valueobject.Severity("unknown"), entity.ErrInvalidFindingSeverity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := entity.NewFinding(tt.id, tt.title, tt.pkg, tt.severity, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewFinding() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFindingResolve(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	finding, err := entity.NewFinding("finding-1", "SQL injection", "github.com/acme/api", valueobject.SeverityHigh, now)
	if err != nil {
		t.Fatalf("NewFinding() error = %v", err)
	}

	resolvedAt := now.Add(time.Hour)
	if err := finding.Resolve(resolvedAt); err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if finding.Status() != entity.FindingStatusResolved {
		t.Errorf("Status() = %q, want %q", finding.Status(), entity.FindingStatusResolved)
	}
	if !finding.UpdatedAt().Equal(resolvedAt) {
		t.Errorf("UpdatedAt() = %v, want %v", finding.UpdatedAt(), resolvedAt)
	}

	if err := finding.Resolve(resolvedAt.Add(time.Hour)); !errors.Is(err, entity.ErrFindingAlreadyResolved) {
		t.Errorf("second Resolve() error = %v, want %v", err, entity.ErrFindingAlreadyResolved)
	}
}

func TestRehydrateFinding(t *testing.T) {
	createdAt := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(2 * time.Hour)

	got, err := entity.RehydrateFinding(
		"finding-1",
		"SQL injection",
		"github.com/acme/api",
		valueobject.SeverityCritical,
		entity.FindingStatusResolved,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("RehydrateFinding() error = %v", err)
	}

	if got.Status() != entity.FindingStatusResolved {
		t.Errorf("Status() = %q, want %q", got.Status(), entity.FindingStatusResolved)
	}
	if !got.CreatedAt().Equal(createdAt) || !got.UpdatedAt().Equal(updatedAt) {
		t.Errorf("timestamps = %v / %v", got.CreatedAt(), got.UpdatedAt())
	}
}

func TestRehydrateFindingValidation(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		status    entity.FindingStatus
		createdAt time.Time
		updatedAt time.Time
		wantErr   error
	}{
		{"invalid status", entity.FindingStatus("ignored"), now, now, entity.ErrInvalidFindingStatus},
		{"missing created time", entity.FindingStatusOpen, time.Time{}, now, entity.ErrInvalidFindingTime},
		{"missing updated time", entity.FindingStatusOpen, now, time.Time{}, entity.ErrInvalidFindingTime},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := entity.RehydrateFinding(
				"finding-1",
				"SQL injection",
				"github.com/acme/api",
				valueobject.SeverityHigh,
				tt.status,
				tt.createdAt,
				tt.updatedAt,
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RehydrateFinding() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
