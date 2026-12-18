package usecase_test

import (
	"context"
	"sort"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
)

type fakeFindingRepository struct {
	findings map[string]*entity.Finding
	saveErr  error
	findErr  error
	listErr  error
}

func newFakeFindingRepository() *fakeFindingRepository {
	return &fakeFindingRepository{findings: make(map[string]*entity.Finding)}
}

func (r *fakeFindingRepository) Save(_ context.Context, finding *entity.Finding) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.findings[finding.ID()] = finding
	return nil
}

func (r *fakeFindingRepository) FindByID(_ context.Context, id string) (*entity.Finding, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	finding, ok := r.findings[id]
	if !ok {
		return nil, repository.ErrFindingNotFound
	}
	return finding, nil
}

func (r *fakeFindingRepository) List(_ context.Context) ([]*entity.Finding, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]*entity.Finding, 0, len(r.findings))
	for _, finding := range r.findings {
		out = append(out, finding)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out, nil
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time { return c.now }

type fixedIDGenerator struct {
	id string
}

func (g fixedIDGenerator) NewID() string { return g.id }
