# Secure CI/CD & GitOps Pipeline Lab

A Go service built with Clean Architecture + DDD + Hexagonal boundaries, delivered through a
secure CI/CD pipeline: Jenkins → security gates → container image → Helm → ArgoCD → K3s.

> The API, container image, local Jenkins + SonarQube CI stack, Helm chart,
> Kyverno policies and ArgoCD Application are implemented and validated on a
> local K3s (k3d) cluster.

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
│   ├── k3s/kyverno/                # admission policies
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

## Kubernetes delivery (Helm, Kyverno, ArgoCD)

The manifests are standard Kubernetes API objects and run on K3s or any other
Kubernetes cluster. On macOS, a lightweight local K3s cluster is available via
k3d (`brew install k3d`):

```sh
k3d cluster create secure-cicd-lab --wait
kubectl config use-context k3d-secure-cicd-lab
k3d image import -c secure-cicd-lab <image>   # or import via ctr for multi-arch
```

`deploy/helm/secure-api` is a hardened chart with non-root pods, read-only root
filesystem, all capabilities dropped, RuntimeDefault seccomp, disabled service
account token automount, probes, resource limits, a default-deny ingress
NetworkPolicy, and support for `image.digest` / `database.existingSecret`.

```sh
make helm-lint
make helm-template

# Local install; create the database Secret first (production-style):
kubectl create namespace secure-cicd-lab
kubectl -n secure-cicd-lab create secret generic secure-api-db \
  --from-literal=DATABASE_URL='postgres://postgres:postgres@secure-api-postgres:5432/findings?sslmode=disable'
helm upgrade --install secure-api deploy/helm/secure-api -n secure-cicd-lab \
  --set image.tag=<commit-sha> --set database.existingSecret=secure-api-db
```

Kyverno `ValidatingPolicy` guardrails in `deploy/k3s/kyverno/` apply to
`secure-cicd-lab` pods: require non-latest image tags, hardened pod security
context, CPU/memory requests+limits, and HTTP `/healthz` liveness/readiness
probes. Apply them after installing Kyverno (v1.20+ policies API):

```sh
kubectl apply -f deploy/k3s/kyverno/
```

Install ArgoCD (includes the Web UI/API in `argocd-server`) and apply the
Application that syncs the Helm chart from `main` into `secure-cicd-lab` with
automated prune/self-heal:

```sh
helm repo add argo https://argoproj.github.io/argo-helm
helm repo update argo
helm upgrade --install argocd argo/argo-cd -n argocd --create-namespace --wait
kubectl -n argocd port-forward svc/argocd-server 8080:443
# UI: https://localhost:8080 (user admin); password:
argocd admin initial-password -n argocd

kubectl apply -f deploy/argocd/application.yaml
```

### Private GitHub repo and GHCR package

For a private repo, give ArgoCD a Git credential (PAT with repository read access):

```sh
kubectl -n argocd create secret generic secure-cicd-gitops-lab-repo \
  --from-literal=type=git \
  --from-literal=url=https://github.com/phiendev/secure-cicd-gitops-lab.git \
  --from-literal=username=<github-user> \
  --from-literal=password=<github-pat> \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl -n argocd label --overwrite secret secure-cicd-gitops-lab-repo \
  argocd.argoproj.io/secret-type=repository
```

For a private GHCR package, create the image pull secret referenced by the
Application (`imagePullSecrets: ghcr-pull`; PAT needs `read:packages`):

```sh
kubectl create namespace secure-cicd-lab --dry-run=client -o yaml | kubectl apply -f -
kubectl -n secure-cicd-lab create secret docker-registry ghcr-pull \
  --docker-server=ghcr.io \
  --docker-username=<github-user> \
  --docker-password=<github-pat> \
  --dry-run=client -o yaml | kubectl apply -f -
```

The chart also expects `secure-api-db` (Secret with `DATABASE_URL`) to exist in
`secure-cicd-lab`; the Application sets `database.existingSecret` so credentials
stay out of Git. Set `image.tag` to the pushed GHCR tag in the Application
`helm.values` (or in `values.yaml`) before syncing.

The chart expects an external Postgres database (the app reads `DATABASE_URL`)
with migrations from `migrations/` applied before rollout. Set the image tag or
digest to an image already pushed to GHCR; the GHCR push stage is enabled when
the repo exists and `SKIP_PUSH=false` with Jenkins credential `ghcr-credentials`.

## Next steps

- [x] `go mod init` and implement the API following the layer boundaries above
- [x] Local Docker-based dev environment
- [x] Jenkins pipeline with SAST, dependency/image scan, secret scan
- [x] Helm chart + Kyverno policies + ArgoCD application (validated on local K3s via k3d)
- [ ] Architecture diagram, security-controls doc and demo evidence in `docs/`
