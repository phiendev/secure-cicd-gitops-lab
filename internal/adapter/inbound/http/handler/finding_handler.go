package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/dto"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/usecase"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/entity"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/repository"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

type CreateFindingUseCase interface {
	Execute(ctx context.Context, in dto.CreateFindingInput) (*dto.FindingOutput, error)
}

type ResolveFindingUseCase interface {
	Execute(ctx context.Context, id string) (*dto.FindingOutput, error)
}

type GetFindingUseCase interface {
	Execute(ctx context.Context, id string) (*dto.FindingOutput, error)
}

type ListFindingsUseCase interface {
	Execute(ctx context.Context) ([]*dto.FindingOutput, error)
}

// FindingHandler translates HTTP requests into application use case calls.
type FindingHandler struct {
	create  CreateFindingUseCase
	resolve ResolveFindingUseCase
	get     GetFindingUseCase
	list    ListFindingsUseCase
}

func NewFindingHandler(
	create CreateFindingUseCase,
	resolve ResolveFindingUseCase,
	get GetFindingUseCase,
	list ListFindingsUseCase,
) *FindingHandler {
	return &FindingHandler{create: create, resolve: resolve, get: get, list: list}
}

type createFindingRequest struct {
	Title    string `json:"title"`
	Package  string `json:"package"`
	Severity string `json:"severity"`
}

func (h *FindingHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !isJSON(r.Header.Get("Content-Type")) {
		writeError(w, http.StatusUnsupportedMediaType, "content type must be application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req createFindingRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain a single JSON object")
		return
	}

	out, err := h.create.Execute(r.Context(), dto.CreateFindingInput{
		Title:    req.Title,
		Package:  req.Package,
		Severity: req.Severity,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (h *FindingHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	out, err := h.resolve.Execute(r.Context(), r.PathValue("id"))
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *FindingHandler) Get(w http.ResponseWriter, r *http.Request) {
	out, err := h.get.Execute(r.Context(), r.PathValue("id"))
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type listFindingsResponse struct {
	Findings []*dto.FindingOutput `json:"findings"`
}

func (h *FindingHandler) List(w http.ResponseWriter, r *http.Request) {
	out, err := h.list.Execute(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listFindingsResponse{Findings: out})
}

type errorResponse struct {
	Error string `json:"error"`
}

func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrFindingNotFound):
		writeError(w, http.StatusNotFound, "finding not found")
	case errors.Is(err, entity.ErrFindingAlreadyResolved):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, usecase.ErrFindingIDRequired),
		errors.Is(err, valueobject.ErrInvalidSeverity),
		errors.Is(err, entity.ErrEmptyFindingID),
		errors.Is(err, entity.ErrEmptyFindingTitle),
		errors.Is(err, entity.ErrEmptyFindingPackage),
		errors.Is(err, entity.ErrInvalidFindingSeverity),
		errors.Is(err, entity.ErrInvalidFindingStatus),
		errors.Is(err, entity.ErrInvalidFindingTime):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
