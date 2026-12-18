# Secure CI/CD & GitOps Pipeline Lab

A Go service built with Clean Architecture + DDD + Hexagonal boundaries, delivered through a
secure CI/CD pipeline: Jenkins → security gates → container image → Helm → ArgoCD → K3s.

> Skeleton only. Application code, pipeline, Helm chart and policies will be added incrementally.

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
│   ├── jenkins/                    # Jenkinsfile & pipeline shared library
│   └── security/                   # SonarQube, Trivy, Gitleaks configs
├── scripts/                        # local dev & demo scripts
├── test/
│   ├── integration/
│   └── e2e/
└── docs/                           # architecture, ADRs, runbooks, diagrams
```

## Next steps

- [ ] `go mod init` and implement the API following the layer boundaries above
- [ ] Local Docker-based dev environment
- [ ] Jenkins pipeline with SAST, dependency/image scan, secret scan
- [ ] Helm chart + Kyverno policies + ArgoCD application on K3s
- [ ] Architecture diagram, security-controls doc and demo evidence in `docs/`
