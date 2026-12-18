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

func TestGetFinding(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	finding, err := entity.NewFinding("finding-1", "SQL injection", "github.com/acme/api", valueobject.SeverityHigh, now)
	if err != nil {
		t.Fatalf("NewFinding() error = %v", err)
	}
	repo := newFakeFindingRepository()
	repo.findings[finding.ID()] = finding

	out, err := usecase.NewGetFinding(repo).Execute(context.Background(), " finding-1 ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.ID != finding.ID() || out.Title != finding.Title() {
		t.Errorf("output = %+v", out)
	}
}

func TestGetFindingNotFound(t *testing.T) {
	_, err := usecase.NewGetFinding(newFakeFindingRepository()).Execute(context.Background(), "missing")
	if !errors.Is(err, repository.ErrFindingNotFound) {
		t.Errorf("Execute() error = %v, want %v", err, repository.ErrFindingNotFound)
	}
}

func TestGetFindingRequiresID(t *testing.T) {
	_, err := usecase.NewGetFinding(newFakeFindingRepository()).Execute(context.Background(), "")
	if !errors.Is(err, usecase.ErrFindingIDRequired) {
		t.Errorf("Execute() error = %v, want %v", err, usecase.ErrFindingIDRequired)
	}
}
