GO ?= go
BINARY ?= bin/api
PKG ?= ./...
ENV_FILE ?= configs/.env
MIGRATE ?= docker compose run --rm migrate
MIGRATE_STEPS ?= 1
IMAGE ?= secure-cicd-gitops-lab/api
TAG ?= local
GITLEAKS_IMAGE ?= zricethezav/gitleaks:v8.30.1
TRIVY_IMAGE ?= aquasec/trivy:0.77.0

ifeq ($(shell uname -s),Darwin)
DOCKER_SOCK ?= /run/host-services/docker.proxy.sock
else
DOCKER_SOCK ?= /var/run/docker.sock
endif

CI_COMPOSE ?= docker compose -f docker-compose.ci.yml
JENKINS_GIT_BRANCH ?= */$(shell git rev-parse --abbrev-ref HEAD)

.DEFAULT_GOAL := help
.PHONY: help run db-up db-down db-reset db-migrate-up db-migrate-down db-migrate-version ci-up ci-down ci-reset ci-build docker-build helm-lint helm-template scan-secrets scan-image build fmt fmt-check vet test test-race test-integration test-cover tidy check clean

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

ci-up: ## Build and start local Jenkins (8085) + SonarQube (9000)
	JENKINS_GIT_BRANCH='$(JENKINS_GIT_BRANCH)' DOCKER_SOCK=$(DOCKER_SOCK) $(CI_COMPOSE) up -d --build --wait jenkins

ci-down: ## Stop local CI stack (keep data)
	DOCKER_SOCK=$(DOCKER_SOCK) $(CI_COMPOSE) down

ci-reset: ## Stop local CI stack and delete its volumes
	DOCKER_SOCK=$(DOCKER_SOCK) $(CI_COMPOSE) down -v

ci-build: ## Trigger the Jenkins pipeline job
	sh ci/jenkins/trigger-build.sh

docker-build: ## Build the container image (IMAGE:TAG)
	docker build -t $(IMAGE):$(TAG) .

helm-lint: ## Lint the Helm chart
	helm lint deploy/helm/secure-api

helm-template: ## Render the Helm chart manifests
	helm template secure-api deploy/helm/secure-api

scan-secrets: ## Scan git history for secrets with Gitleaks
	docker run --rm \
		-v "$(PWD):/repo" \
		$(GITLEAKS_IMAGE) detect \
		--source=/repo \
		--redact \
		--config=/repo/ci/security/gitleaks.toml

scan-image: docker-build ## Scan IMAGE:TAG for HIGH/CRITICAL vulnerabilities
	docker run --rm \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v "$(PWD)/ci/security:/security:ro" \
		$(TRIVY_IMAGE) image \
		--config /security/trivy.yaml \
		$(IMAGE):$(TAG)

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
