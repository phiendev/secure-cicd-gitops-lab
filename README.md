# Secure CI/CD & GitOps Pipeline Lab

A Go service built with Clean Architecture + DDD + Hexagonal boundaries, delivered through a
secure CI/CD pipeline: Jenkins → security gates → container image → Helm → ArgoCD → K3s.

> The API, container image and local Jenkins + SonarQube CI stack are implemented.
> Helm chart, Kyverno policies and ArgoCD application on K3s are next.

## Quick start

```sh
cp configs/.env.example configs/.env
make db-migrate-up      # Postgres 16 on localhost:5433 + migrations
make run                # API on localhost:8080: /healthz, /findings
make check              # gofmt check + go vet + unit tests
make scan-secrets       # Gitleaks over git history
make docker-build       # distroless nonroot image
make scan-image         # Trivy HIGH/CRITICAL vuln + secret scan
```

## Local CI stack

Independent Jenkins + SonarQube Community Build stack (does not touch any other
Jenkins container). Jenkins builds the local checkout at `/src/secure-cicd-gitops-lab`
on the current git branch.

```sh
make ci-up       # Jenkins http://localhost:8085 (admin/admin), SonarQube http://localhost:9000
make ci-build    # trigger the Jenkinsfile pipeline
make ci-down     # stop stack, keep volumes
make ci-reset    # stop stack and delete CI volumes
```

SonarQube admin password is `SonarLocal123!` (override with `SONAR_ADMIN_PASSWORD`);
the Jenkins credential `sonar-token` is generated automatically at startup.
Pipeline stages: Checkout → Secret scan (Gitleaks) → Test (`go test -race`) →
SAST (SonarQube) → Build image → Scan image (Trivy). The GHCR push stage runs
only on `main` once the GitHub repo exists and a Jenkins username/password
credential `ghcr-credentials` is added; set `SKIP_PUSH=false` to enable it.
`make ci-up` builds the Jenkins image; pipeline containers share the named
volume `secure-cicd-gitops-lab-ci-workspace` with the workspace.

## Architecture

Dependency rule: `domain` ← `application` ← `adapter` / `platform`.

| Layer | Responsibility |
|---|---|
| `internal/domain` | Pure business model: entities, value objects, domain services/events, repository interfaces. No framework imports. |
| `internal/application` | Use cases, DTOs, outbound port interfaces. Orchestrates domain logic. |
| `internal/adapter/inbound` | Input adapters (HTTP handlers, middleware, router). |
| `internal/adapter/outbound` | Output adapters (PostgreSQL repository implementation, external clients). |
| `internal/platform` | Technical bootstrap/wiring: config, database, logger, HTTP server. |
| `cmd/api` | Composition root — the only place that wires everything together. |

Unit tests live next to Go packages (`*_test.go`); cross-package integration and E2E tests live in `test/`.

```
.
├── cmd/api/                        # main entrypoint / composition root
├── internal/
│   ├── domain/
│   │   ├── entity/                 # aggregates & entities
│   │   ├── valueobject/            # immutable value types
│   │   ├── service/                # domain services
│   │   ├── event/                  # domain events
│   │   └── repository/             # repository interfaces (ports owned by domain)
│   ├── application/
│   │   ├── usecase/                # application services / use cases
│   │   ├── dto/                    # input/output models
│   │   └── port/                   # outbound ports (external services, unit of work)
│   ├── adapter/
│   │   ├── inbound/http/
│   │   │   ├── handler/            # HTTP handlers
│   │   │   ├── middleware/         # auth, logging, recovery, rate limit
│   │   │   └── router/             # route registration
│   │   └── outbound/persistence/
│   │       └── postgres/           # repository implementations
│   └── platform/                   # config, database, logger, httpserver
├── api/openapi/                    # OpenAPI specification
├── configs/                        # non-secret runtime config examples
├── migrations/                     # database migrations
├── deploy/
│   ├── helm/secure-api/            # Helm chart (+ templates/)
│   ├── k8s/kyverno/                # admission policies
│   └── argocd/                     # GitOps application manifests
├── ci/
│   ├── jenkins/                    # Jenkinsfile, Dockerfile, init.groovy, trigger script
│   ├── sonar/                      # SonarQube token bootstrap script
│   └── security/                   # SonarQube, Trivy, Gitleaks configs
├── docker-compose.yml              # local Postgres (5433) + migration runner
├── docker-compose.ci.yml           # local Jenkins (8085) + SonarQube (9000) stack
├── Dockerfile                      # multi-stage distroless nonroot image
├── scripts/                        # local dev & demo scripts
├── test/
│   ├── integration/
│   └── e2e/
└── docs/                           # architecture, ADRs, runbooks, diagrams
```

## Next steps

- [x] `go mod init` and implement the API following the layer boundaries above
- [x] Local Docker-based dev environment
- [x] Jenkins pipeline with SAST, dependency/image scan, secret scan
- [ ] Helm chart + Kyverno policies + ArgoCD application on K3s
- [ ] Architecture diagram, security-controls doc and demo evidence in `docs/`
