package config_test

import (
	"errors"
	"testing"
	"time"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/platform/config"
)

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/findings")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SHUTDOWN_TIMEOUT", "5s")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":9090" || cfg.LogLevel != "debug" {
		t.Errorf("config = %+v", cfg)
	}
	if cfg.ShutdownTimeout != 5*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 5s", cfg.ShutdownTimeout)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/findings")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.LogLevel != "info" {
		t.Errorf("config defaults = %+v", cfg)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 10s", cfg.ShutdownTimeout)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", " ")

	if _, err := config.Load(); !errors.Is(err, config.ErrDatabaseURLRequired) {
		t.Fatalf("Load() error = %v, want %v", err, config.ErrDatabaseURLRequired)
	}
}

func TestLoadRejectsInvalidShutdownTimeout(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/findings")
	t.Setenv("SHUTDOWN_TIMEOUT", "0s")

	if _, err := config.Load(); !errors.Is(err, config.ErrInvalidShutdownTimeout) {
		t.Fatalf("Load() error = %v, want %v", err, config.ErrInvalidShutdownTimeout)
	}
}
