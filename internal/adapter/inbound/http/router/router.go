package router

import (
	"net/http"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/handler"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/middleware"
)

// New registers HTTP routes and wraps them with baseline middleware.
func New(findingHandler *handler.FindingHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /findings", findingHandler.Create)
	mux.HandleFunc("GET /findings", findingHandler.List)
	mux.HandleFunc("GET /findings/{id}", findingHandler.Get)
	mux.HandleFunc("POST /findings/{id}/resolve", findingHandler.Resolve)

	return middleware.Recoverer(middleware.SecurityHeaders(mux))
}
