package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/handler"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
)

type stubCreate struct {
	out *dto.FindingOutput
	err error
	got dto.CreateFindingInput
}

func (s *stubCreate) Execute(_ context.Context, in dto.CreateFindingInput) (*dto.FindingOutput, error) {
	s.got = in
	return s.out, s.err
}

type stubResolve struct {
	out *dto.FindingOutput
	err error
	id  string
}

func (s *stubResolve) Execute(_ context.Context, id string) (*dto.FindingOutput, error) {
	s.id = id
	return s.out, s.err
}

type stubGet struct {
	out *dto.FindingOutput
	err error
	id  string
}

func (s *stubGet) Execute(_ context.Context, id string) (*dto.FindingOutput, error) {
	s.id = id
	return s.out, s.err
}

type stubList struct {
	out []*dto.FindingOutput
	err error
}

func (s *stubList) Execute(_ context.Context) ([]*dto.FindingOutput, error) {
	return s.out, s.err
}

func TestCreateFinding(t *testing.T) {
	create := &stubCreate{out: &dto.FindingOutput{ID: "finding-1", Status: "open"}}
	h := handler.NewFindingHandler(create, &stubResolve{}, &stubGet{}, &stubList{})

	req := httptest.NewRequest(http.MethodPost, "/findings", strings.NewReader(`{"title":"SQL injection","package":"github.com/acme/api","severity":"high"}`))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if create.got.Title != "SQL injection" || create.got.Package != "github.com/acme/api" || create.got.Severity != "high" {
		t.Errorf("use case input = %+v", create.got)
	}
	var got dto.FindingOutput
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "finding-1" {
		t.Errorf("response ID = %q", got.ID)
	}
}

func TestCreateFindingRejectsInvalidRequests(t *testing.T) {
	h := handler.NewFindingHandler(&stubCreate{}, &stubResolve{}, &stubGet{}, &stubList{})

	tests := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
	}{
		{"wrong content type", "text/plain", `{}`, http.StatusUnsupportedMediaType},
		{"invalid json", "application/json", `{`, http.StatusBadRequest},
		{"unknown field", "application/json", `{"title":"x","package":"y","severity":"high","extra":true}`, http.StatusBadRequest},
		{"multiple objects", "application/json", `{}{} `, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/findings", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			h.Create(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateFindingMapsDomainErrors(t *testing.T) {
	create := &stubCreate{err: entity.ErrEmptyFindingTitle}
	h := handler.NewFindingHandler(create, &stubResolve{}, &stubGet{}, &stubList{})
	req := httptest.NewRequest(http.MethodPost, "/findings", strings.NewReader(`{"title":"","package":"pkg","severity":"high"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetFindingNotFound(t *testing.T) {
	get := &stubGet{err: repository.ErrFindingNotFound}
	h := handler.NewFindingHandler(&stubCreate{}, &stubResolve{}, get, &stubList{})
	req := httptest.NewRequest(http.MethodGet, "/findings/missing", nil)
	req.SetPathValue("id", "missing")
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if get.id != "missing" {
		t.Errorf("path id = %q, want missing", get.id)
	}
}

func TestResolveFindingConflict(t *testing.T) {
	resolve := &stubResolve{err: entity.ErrFindingAlreadyResolved}
	h := handler.NewFindingHandler(&stubCreate{}, resolve, &stubGet{}, &stubList{})
	req := httptest.NewRequest(http.MethodPost, "/findings/finding-1/resolve", nil)
	req.SetPathValue("id", "finding-1")
	rec := httptest.NewRecorder()

	h.Resolve(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestListFindings(t *testing.T) {
	list := &stubList{out: []*dto.FindingOutput{{ID: "finding-1"}, {ID: "finding-2"}}}
	h := handler.NewFindingHandler(&stubCreate{}, &stubResolve{}, &stubGet{}, list)
	req := httptest.NewRequest(http.MethodGet, "/findings", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		Findings []dto.FindingOutput `json:"findings"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Findings) != 2 {
		t.Errorf("len(findings) = %d, want 2", len(body.Findings))
	}
}

func TestUnexpectedErrorDoesNotLeakDetails(t *testing.T) {
	get := &stubGet{err: errors.New("database connection lost")}
	h := handler.NewFindingHandler(&stubCreate{}, &stubResolve{}, get, &stubList{})
	req := httptest.NewRequest(http.MethodGet, "/findings/finding-1", nil)
	req.SetPathValue("id", "finding-1")
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "database") {
		t.Errorf("response leaked internal error: %s", rec.Body.String())
	}
}
