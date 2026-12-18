package usecase

import (
	"context"
	"strings"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/port"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
)

// ResolveFinding marks an existing finding as resolved.
type ResolveFinding struct {
	repo  repository.FindingRepository
	clock port.Clock
}

func NewResolveFinding(repo repository.FindingRepository, clock port.Clock) *ResolveFinding {
	return &ResolveFinding{repo: repo, clock: clock}
}

func (uc *ResolveFinding) Execute(ctx context.Context, id string) (*dto.FindingOutput, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrFindingIDRequired
	}

	finding, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := finding.Resolve(uc.clock.Now()); err != nil {
		return nil, err
	}
	if err := uc.repo.Save(ctx, finding); err != nil {
		return nil, err
	}
	return toFindingOutput(finding), nil
}
