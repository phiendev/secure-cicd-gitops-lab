package router_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/handler"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/router"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
)

type stubCreate struct {
	panicMsg string
}

func (s *stubCreate) Execute(_ context.Context, in dto.CreateFindingInput) (*dto.FindingOutput, error) {
	if s.panicMsg != "" {
		panic(s.panicMsg)
	}
	return &dto.FindingOutput{ID: "finding-1", Title: in.Title, Status: "open"}, nil
}

type stubResolve struct{ id string }

func (s *stubResolve) Execute(_ context.Context, id string) (*dto.FindingOutput, error) {
	s.id = id
	return &dto.FindingOutput{ID: id, Status: "resolved"}, nil
}

type stubGet struct{ id string }

func (s *stubGet) Execute(_ context.Context, id string) (*dto.FindingOutput, error) {
	s.id = id
	return &dto.FindingOutput{ID: id}, nil
}

type stubList struct{}

func (s *stubList) Execute(_ context.Context) ([]*dto.FindingOutput, error) {
	return []*dto.FindingOutput{}, nil
}

func newRouter(create *stubCreate) (http.Handler, *stubResolve, *stubGet) {
	resolve := &stubResolve{}
	get := &stubGet{}
	h := handler.NewFindingHandler(create, resolve, get, &stubList{})
	return router.New(h), resolve, get
}

func TestRoutesAndMiddleware(t *testing.T) {
	create := &stubCreate{}
	h, resolve, get := newRouter(create)

	req := httptest.NewRequest(http.MethodGet, "/findings/finding-1", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
	}
	if get.id != "finding-1" {
		t.Errorf("GET path id = %q", get.id)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}

	req = httptest.NewRequest(http.MethodPost, "/findings/finding-1/resolve", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("resolve status = %d, want %d", rec.Code, http.StatusOK)
	}
	if resolve.id != "finding-1" {
		t.Errorf("resolve path id = %q", resolve.id)
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Errorf("healthz = %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/findings", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /findings status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestRecovererReturnsJSON500(t *testing.T) {
	h, _, _ := newRouter(&stubCreate{panicMsg: "boom"})
	req := httptest.NewRequest(http.MethodPost, "/findings", strings.NewReader(`{"title":"x","package":"y","severity":"high"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("response leaked panic details: %s", rec.Body.String())
	}
}
