package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/handler"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/inbound/http/router"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/adapter/outbound/persistence/postgres"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/application/usecase"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/clock"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/config"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/database"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/httpserver"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/idgen"
	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Error("close database", "error", err)
		}
	}()

	repo := postgres.NewFindingRepository(db)
	clk := clock.System{}
	ids := idgen.Generator{}

	createFinding := usecase.NewCreateFinding(repo, clk, ids)
	resolveFinding := usecase.NewResolveFinding(repo, clk)
	getFinding := usecase.NewGetFinding(repo)
	listFindings := usecase.NewListFindings(repo)

	findingHandler := handler.NewFindingHandler(createFinding, resolveFinding, getFinding, listFindings)
	srv := httpserver.New(cfg.HTTPAddr, router.New(findingHandler))

	log.Info("http server starting", "addr", cfg.HTTPAddr)
	if err := httpserver.Run(ctx, srv, cfg.ShutdownTimeout); err != nil {
		return fmt.Errorf("run http server: %w", err)
	}
	log.Info("http server stopped")
	return nil
}
