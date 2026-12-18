package usecase

import (
	"context"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/port"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

// CreateFinding creates a new security finding from a scanner result.
type CreateFinding struct {
	repo  repository.FindingRepository
	clock port.Clock
	ids   port.IDGenerator
}

func NewCreateFinding(repo repository.FindingRepository, clock port.Clock, ids port.IDGenerator) *CreateFinding {
	return &CreateFinding{repo: repo, clock: clock, ids: ids}
}

func (uc *CreateFinding) Execute(ctx context.Context, in dto.CreateFindingInput) (*dto.FindingOutput, error) {
	severity, err := valueobject.ParseSeverity(in.Severity)
	if err != nil {
		return nil, err
	}

	finding, err := entity.NewFinding(uc.ids.NewID(), in.Title, in.Package, severity, uc.clock.Now())
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, finding); err != nil {
		return nil, err
	}
	return toFindingOutput(finding), nil
}
