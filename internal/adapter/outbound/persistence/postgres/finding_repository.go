package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

// FindingRepository is the PostgreSQL implementation of repository.FindingRepository.
type FindingRepository struct {
	db *sql.DB
}

func NewFindingRepository(db *sql.DB) *FindingRepository {
	return &FindingRepository{db: db}
}

func (r *FindingRepository) Save(ctx context.Context, finding *entity.Finding) error {
	const query = `
INSERT INTO findings (id, title, package_name, severity, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE SET
	title = EXCLUDED.title,
	package_name = EXCLUDED.package_name,
	severity = EXCLUDED.severity,
	status = EXCLUDED.status,
	updated_at = EXCLUDED.updated_at`

	_, err := r.db.ExecContext(
		ctx,
		query,
		finding.ID(),
		finding.Title(),
		finding.Package(),
		string(finding.Severity()),
		string(finding.Status()),
		finding.CreatedAt(),
		finding.UpdatedAt(),
	)
	if err != nil {
		return fmt.Errorf("save finding: %w", err)
	}
	return nil
}

func (r *FindingRepository) FindByID(ctx context.Context, id string) (*entity.Finding, error) {
	const query = `
SELECT id, title, package_name, severity, status, created_at, updated_at
FROM findings
WHERE id = $1`

	finding, err := scanFinding(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrFindingNotFound
		}
		return nil, fmt.Errorf("find finding %q: %w", id, err)
	}
	return finding, nil
}

func (r *FindingRepository) List(ctx context.Context) ([]*entity.Finding, error) {
	const query = `
SELECT id, title, package_name, severity, status, created_at, updated_at
FROM findings
ORDER BY created_at DESC, id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list findings: %w", err)
	}
	defer rows.Close()

	findings := make([]*entity.Finding, 0)
	for rows.Next() {
		finding, err := scanFinding(rows)
		if err != nil {
			return nil, fmt.Errorf("scan finding: %w", err)
		}
		findings = append(findings, finding)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate findings: %w", err)
	}
	return findings, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanFinding(row rowScanner) (*entity.Finding, error) {
	var (
		id, title, pkg, severity, status string
		createdAt, updatedAt             time.Time
	)
	if err := row.Scan(&id, &title, &pkg, &severity, &status, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	finding, err := entity.RehydrateFinding(
		id,
		title,
		pkg,
		valueobject.Severity(severity),
		entity.FindingStatus(status),
		createdAt,
		updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("rehydrate finding: %w", err)
	}
	return finding, nil
}
