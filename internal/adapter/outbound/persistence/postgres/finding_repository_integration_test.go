//go:build integration

package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/outbound/persistence/postgres"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestFindingRepositoryIntegration(t *testing.T) {
	ctx := context.Background()

	pg, err := tcpostgres.Run(
		ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("findings"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := pg.Terminate(ctx); err != nil {
			t.Logf("terminate postgres: %v", err)
		}
	})

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "migrations", "0001_create_findings.up.sql"))
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	repo := postgres.NewFindingRepository(db)
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	t.Run("save and find by id", func(t *testing.T) {
		finding, err := entity.NewFinding("finding-1", "SQL injection", "github.com/acme/api", valueobject.SeverityHigh, now)
		if err != nil {
			t.Fatalf("NewFinding() error = %v", err)
		}
		if err := repo.Save(ctx, finding); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.FindByID(ctx, "finding-1")
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		if got.Title() != finding.Title() || got.Package() != finding.Package() {
			t.Errorf("got = %+v", got)
		}
		if got.Severity() != valueobject.SeverityHigh || got.Status() != entity.FindingStatusOpen {
			t.Errorf("severity/status = %q/%q", got.Severity(), got.Status())
		}
		if !got.CreatedAt().Equal(now) {
			t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), now)
		}
	})

	t.Run("save resolved finding", func(t *testing.T) {
		finding, err := repo.FindByID(ctx, "finding-1")
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		resolvedAt := now.Add(time.Hour)
		if err := finding.Resolve(resolvedAt); err != nil {
			t.Fatalf("Resolve() error = %v", err)
		}
		if err := repo.Save(ctx, finding); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.FindByID(ctx, "finding-1")
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		if got.Status() != entity.FindingStatusResolved {
			t.Errorf("Status() = %q, want resolved", got.Status())
		}
		if !got.UpdatedAt().Equal(resolvedAt) {
			t.Errorf("UpdatedAt() = %v, want %v", got.UpdatedAt(), resolvedAt)
		}
	})

	t.Run("find missing returns not found", func(t *testing.T) {
		if _, err := repo.FindByID(ctx, "missing"); !errors.Is(err, repository.ErrFindingNotFound) {
			t.Fatalf("FindByID() error = %v, want %v", err, repository.ErrFindingNotFound)
		}
	})

	t.Run("list findings", func(t *testing.T) {
		finding, err := entity.NewFinding("finding-2", "Hardcoded secret", "github.com/acme/api", valueobject.SeverityCritical, now.Add(2*time.Hour))
		if err != nil {
			t.Fatalf("NewFinding() error = %v", err)
		}
		if err := repo.Save(ctx, finding); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len(List()) = %d, want 2", len(got))
		}
		if got[0].ID() != "finding-2" || got[1].ID() != "finding-1" {
			t.Errorf("List() order = %q, %q", got[0].ID(), got[1].ID())
		}
	})
}
