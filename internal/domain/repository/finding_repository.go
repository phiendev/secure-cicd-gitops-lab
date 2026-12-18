package repository

import (
	"context"
	"errors"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
)

// ErrFindingNotFound is returned by FindingRepository when a finding does not exist.
var ErrFindingNotFound = errors.New("finding not found")

// FindingRepository is the outbound persistence port for the Finding aggregate.
// Implementations belong to the outbound adapter layer (e.g. persistence/postgres).
type FindingRepository interface {
	// Save inserts or updates a finding.
	Save(ctx context.Context, finding *entity.Finding) error

	// FindByID returns the finding with the given id, or ErrFindingNotFound.
	FindByID(ctx context.Context, id string) (*entity.Finding, error)

	// List returns all findings.
	List(ctx context.Context) ([]*entity.Finding, error)
}
