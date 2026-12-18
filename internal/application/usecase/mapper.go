package usecase

import (
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
)

func toFindingOutput(f *entity.Finding) *dto.FindingOutput {
	return &dto.FindingOutput{
		ID:        f.ID(),
		Title:     f.Title(),
		Package:   f.Package(),
		Severity:  string(f.Severity()),
		Status:    string(f.Status()),
		CreatedAt: f.CreatedAt(),
		UpdatedAt: f.UpdatedAt(),
	}
}
