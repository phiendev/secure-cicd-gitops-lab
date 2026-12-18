package usecase

import (
	"context"
	"strings"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
)

// GetFinding returns a single finding by id.
type GetFinding struct {
	repo repository.FindingRepository
}

func NewGetFinding(repo repository.FindingRepository) *GetFinding {
	return &GetFinding{repo: repo}
}

func (uc *GetFinding) Execute(ctx context.Context, id string) (*dto.FindingOutput, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrFindingIDRequired
	}

	finding, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toFindingOutput(finding), nil
}
