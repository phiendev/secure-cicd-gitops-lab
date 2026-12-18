package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/usecase"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestCreateFinding(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repo := newFakeFindingRepository()
	uc := usecase.NewCreateFinding(repo, fixedClock{now: now}, fixedIDGenerator{id: "finding-1"})

	out, err := uc.Execute(context.Background(), dto.CreateFindingInput{
		Title:    " SQL injection in login endpoint ",
		Package:  " github.com/acme/api ",
		Severity: " HIGH ",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if out.ID != "finding-1" || out.Title != "SQL injection in login endpoint" {
		t.Errorf("output = %+v", out)
	}
	if out.Severity != string(valueobject.SeverityHigh) {
		t.Errorf("Severity = %q, want %q", out.Severity, valueobject.SeverityHigh)
	}
	if out.Status != string(entity.FindingStatusOpen) {
		t.Errorf("Status = %q, want %q", out.Status, entity.FindingStatusOpen)
	}
	if !out.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt = %v, want %v", out.CreatedAt, now)
	}

	stored, ok := repo.findings["finding-1"]
	if !ok {
		t.Fatal("finding was not saved")
	}
	if stored.Package() != "github.com/acme/api" {
		t.Errorf("stored Package = %q", stored.Package())
	}
}

func TestCreateFindingRejectsInvalidSeverity(t *testing.T) {
	repo := newFakeFindingRepository()
	uc := usecase.NewCreateFinding(repo, fixedClock{now: time.Now()}, fixedIDGenerator{id: "finding-1"})

	_, err := uc.Execute(context.Background(), dto.CreateFindingInput{
		Title:    "SQL injection",
		Package:  "github.com/acme/api",
		Severity: "urgent",
	})
	if !errors.Is(err, valueobject.ErrInvalidSeverity) {
		t.Fatalf("Execute() error = %v, want %v", err, valueobject.ErrInvalidSeverity)
	}
	if len(repo.findings) != 0 {
		t.Fatal("finding must not be saved when validation fails")
	}
}
