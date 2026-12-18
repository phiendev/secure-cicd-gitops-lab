package usecase

import (
	"context"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
)

// ListFindings returns all findings.
type ListFindings struct {
	repo repository.FindingRepository
}

func NewListFindings(repo repository.FindingRepository) *ListFindings {
	return &ListFindings{repo: repo}
}

func (uc *ListFindings) Execute(ctx context.Context) ([]*dto.FindingOutput, error) {
	findings, err := uc.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*dto.FindingOutput, 0, len(findings))
	for _, f := range findings {
		out = append(out, toFindingOutput(f))
	}
	return out, nil
}
