package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/usecase"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestListFindings(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	repo := newFakeFindingRepository()
	for _, spec := range []struct {
		id, title string
		severity  valueobject.Severity
	}{
		{"finding-2", "Hardcoded secret", valueobject.SeverityCritical},
		{"finding-1", "SQL injection", valueobject.SeverityHigh},
	} {
		finding, err := entity.NewFinding(spec.id, spec.title, "github.com/acme/api", spec.severity, now)
		if err != nil {
			t.Fatalf("NewFinding() error = %v", err)
		}
		repo.findings[finding.ID()] = finding
	}

	out, err := usecase.NewListFindings(repo).Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("len(output) = %d, want 2", len(out))
	}
	if out[0].ID != "finding-1" || out[1].ID != "finding-2" {
		t.Errorf("output order = %q, %q", out[0].ID, out[1].ID)
	}
}
