GO ?= go
BINARY ?= bin/api
PKG ?= ./...
ENV_FILE ?= configs/.env
MIGRATE ?= docker compose run --rm migrate
MIGRATE_STEPS ?= 1

.DEFAULT_GOAL := help
.PHONY: help run db-up db-down db-reset db-migrate-up db-migrate-down db-migrate-version build fmt fmt-check vet test test-race test-integration test-cover tidy check clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?## / { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

db-up: ## Start local Postgres in Docker (port 5433) and wait until healthy
	docker compose up -d --wait db

db-down: ## Stop local Postgres container (keep data)
	docker compose down

db-reset: ## Recreate local Postgres container and re-run all migrations
	docker compose down -v
	docker compose up -d --wait db
	$(MIGRATE) up

db-migrate-up: db-up ## Apply all pending migrations
	$(MIGRATE) up

db-migrate-down: db-up ## Roll back MIGRATE_STEPS migration(s) (default 1)
	$(MIGRATE) down $(MIGRATE_STEPS)

db-migrate-version: db-up ## Show current migration version
	$(MIGRATE) version

run: db-migrate-up ## Run the API locally using configs/.env
	@test -f $(ENV_FILE) || { echo "missing $(ENV_FILE): cp configs/.env.example $(ENV_FILE)"; exit 1; }
	set -a; . ./$(ENV_FILE); set +a; $(GO) run ./cmd/api

build: ## Build the API binary into bin/api
	@mkdir -p bin
	$(GO) build -o $(BINARY) ./cmd/api

fmt: ## Format Go source files
	$(GO) fmt $(PKG)

fmt-check: ## Fail if any Go file is not gofmt-ed
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*'))" || \
		(echo "gofmt needed for:"; gofmt -l $$(find . -name '*.go' -not -path './vendor/*'); exit 1)

vet: ## Run go vet
	$(GO) vet $(PKG)

test: ## Run unit tests
	$(GO) test $(PKG)

test-race: ## Run unit tests with the race detector
	$(GO) test -race $(PKG)

test-integration: ## Run integration tests (requires Docker)
	$(GO) test -tags=integration $(PKG)

test-cover: ## Run tests and generate coverage.html
	$(GO) test -coverprofile=coverage.out $(PKG)
	$(GO) tool cover -html=coverage.out -o coverage.html

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

check: fmt-check vet test ## Format check, vet and unit tests

clean: ## Remove build, coverage and report artifacts
	rm -rf bin dist coverage.out coverage.html reports artifacts scan-results
