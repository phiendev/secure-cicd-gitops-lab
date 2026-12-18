package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/usecase"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestResolveFinding(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	finding, err := entity.NewFinding("finding-1", "SQL injection", "github.com/acme/api", valueobject.SeverityHigh, now)
	if err != nil {
		t.Fatalf("NewFinding() error = %v", err)
	}
	repo := newFakeFindingRepository()
	repo.findings[finding.ID()] = finding

	resolvedAt := now.Add(time.Hour)
	uc := usecase.NewResolveFinding(repo, fixedClock{now: resolvedAt})

	out, err := uc.Execute(context.Background(), " finding-1 ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.Status != string(entity.FindingStatusResolved) {
		t.Errorf("Status = %q, want %q", out.Status, entity.FindingStatusResolved)
	}
	if !out.UpdatedAt.Equal(resolvedAt) {
		t.Errorf("UpdatedAt = %v, want %v", out.UpdatedAt, resolvedAt)
	}

	if _, err := uc.Execute(context.Background(), "finding-1"); !errors.Is(err, entity.ErrFindingAlreadyResolved) {
		t.Errorf("second Execute() error = %v, want %v", err, entity.ErrFindingAlreadyResolved)
	}
}

func TestResolveFindingRequiresID(t *testing.T) {
	uc := usecase.NewResolveFinding(newFakeFindingRepository(), fixedClock{now: time.Now()})

	if _, err := uc.Execute(context.Background(), " "); !errors.Is(err, usecase.ErrFindingIDRequired) {
		t.Errorf("Execute() error = %v, want %v", err, usecase.ErrFindingIDRequired)
	}
}

func TestResolveFindingNotFound(t *testing.T) {
	uc := usecase.NewResolveFinding(newFakeFindingRepository(), fixedClock{now: time.Now()})

	if _, err := uc.Execute(context.Background(), "missing"); !errors.Is(err, repository.ErrFindingNotFound) {
		t.Errorf("Execute() error = %v, want %v", err, repository.ErrFindingNotFound)
	}
}
