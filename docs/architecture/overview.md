# Architecture overview

The lab demonstrates a secure software delivery path: a Go API with strict
layer boundaries, built and scanned by Jenkins, published to a private
registry, admitted by Kyverno policies, and continuously reconciled into K3s by
ArgoCD from a private GitHub repository.

Related docs: [Security controls](../security-controls.md) ·
[Demo evidence](../evidence.md) · [Local runbook](../runbooks/local-demo.md)

## 1. Delivery and trust flow

```mermaid
flowchart LR
    dev["Developer"] -->|"git push / PR"| git["Private GitHub repo"]
    git --> ci

    subgraph ci["Local CI stack: Docker Compose"]
        direction TB
        gitleaks["Gitleaks secret scan"] --> test["go test -race + coverage"]
        test --> sonar["SonarQube SAST + Quality Gate"]
        sonar --> build["Docker build"]
        build --> trivy["Trivy image scan"]
    end

    ci -->|"push on main when enabled"| ghcr["Private GHCR image"]
    git -->|"repo credential (PAT)"| argo["ArgoCD Application"]
    ghcr -->|"imagePullSecrets: ghcr-pull"| argo
    argo -->|"Helm chart deploy/helm/secure-api"| k3s["K3s cluster"]
    k3s --> kyverno["Kyverno admission\n4 Deny policies"]
    kyverno --> api["secure-api pod"]
    api -->|"DATABASE_URL"| pg[("PostgreSQL 16 external")]
```

**Trust boundaries**

| Zone | Assets | Access path | Notes |
|---|---|---|---|
| Developer / local machine | Source, local `.env`, PAT | Git, Docker, kubectl | `.env` ignored; no PAT in Git; local demo only |
| Private GitHub / GHCR | Repo `main`, container tags | ArgoCD repo Secret, `ghcr-pull` Secret | Private repo/package; PATs created out-of-band |
| Local CI stack (Docker) | Jenkins, SonarQube, `sonar-db` | Host ports `8085`, `9000`; Docker socket mounted into Jenkins | Isolated compose project/network; local demo credentials |
| K3s cluster | ArgoCD, Kyverno, app, Postgres | kubeconfig | Single-node k3d cluster; local admin access |
| App namespace `secure-cicd-lab` | Deployment, Service, ConfigMap, Secret, NetworkPolicy | ClusterIP + port-forward | Kyverno validates every Pod CREATE/UPDATE |
| Database namespace `secure-api-db` | PostgreSQL 16 Deployment/Service/PVC, migration Job | Cluster DNS `secure-api-postgres:5432` | External to the Helm chart by design |

## 2. Runtime topology (local demo)

```mermaid
flowchart TB
    subgraph external["Private external services"]
        repo["GitHub repo\nphiendev/secure-cicd-gitops-lab (main)"]
        registry["GHCR\nsecure-cicd-gitops-lab (private)"]
    end

    subgraph docker["Docker Compose: CI stack"]
        jenkins["Jenkins :8085\npipeline secure-cicd-gitops-lab"]
        sonar["SonarQube Community :9000"]
        sonardb[("sonar-db :5432")]
        sonar --- sonardb
    end

    subgraph k3s["K3s cluster: secure-cicd-lab (k3d, single node)"]
        subgraph nsArgo["namespace argocd"]
            argo["ArgoCD server + application-controller\nApplication: secure-cicd-gitops-lab"]
        end
        subgraph nsKyv["namespace kyverno"]
            kyv["Kyverno admission controller\n4 ValidatingPolicy (Deny)"]
        end
        subgraph nsApp["namespace secure-cicd-lab"]
            svc["Service secure-api :80"]
            deploy["Deployment secure-api\n1 replica, Helm release secure-api"]
            cm["ConfigMap secure-api-config"]
            sec["Secret secure-api-db + Secret ghcr-pull"]
            np["NetworkPolicy secure-api\nIngress TCP/80"]
        end
        subgraph nsDb["namespace secure-api-db"]
            pg[("PostgreSQL 16\nService secure-api-postgres :5432\nPVC postgres-data 1Gi")]
            mig["Job migrate (Completed)"]
        end
    end

    jenkins -->|"SAST + token"| sonar
    jenkins -->|"optional push on main"| registry
    repo -->|"sync main: deploy/helm/secure-api"| argo
    registry -->|"pull image"| deploy
    argo -->|"Helm apply"| deploy
    kyv -.->|"admission review"| deploy
    np -.-> deploy
    svc --> deploy
    cm --> deploy
    sec --> deploy
    deploy -->|"pgx :5432"| pg
    mig --> pg
```

Cluster components (verified state in [`docs/evidence.md`](../evidence.md) §3–5):

| Namespace | Objects |
|---|---|
| `argocd` | Helm release `argocd` (`argo-cd 9.1.7`, ArgoCD `v3.2.1`), Application `secure-cicd-gitops-lab`, repo Secret `secure-cicd-gitops-lab-repo` |
| `kyverno` | Helm release `kyverno` (`kyverno 3.10.0`, Kyverno `v1.20.0`), 4 `ValidatingPolicy` resources |
| `secure-cicd-lab` | Deployment/ReplicaSet/Pod `secure-api`, Service `secure-api` (ClusterIP 80→8080), ServiceAccount `secure-api`, ConfigMap `secure-api-config`, Secrets `secure-api-db` + `ghcr-pull`, NetworkPolicy `secure-api` |
| `secure-api-db` | Deployment `secure-api-postgres` (`postgres:16-alpine`, 1/1), Service `secure-api-postgres:5432`, PVC `postgres-data` (1Gi, `local-path`), completed Job `migrate` |

## 3. Application architecture

The Go service (`cmd/api`) is the composition root; dependencies point inward:
`domain` ← `application` ← `adapter` / `platform`.

| Layer | Packages | Responsibility |
|---|---|---|
| Domain | `internal/domain/entity`, `valueobject`, `repository` | `Finding` entity, severity value object, invariants, repository interface; no framework imports |
| Application | `internal/application/usecase`, `dto`, `port` | Create/get/list/resolve findings, clock and ID generator ports, DTO mapping |
| Inbound adapter | `internal/adapter/inbound/http/{handler,middleware,router}` | HTTP handlers, JSON validation/limits, security headers, panic recovery, route registration |
| Outbound adapter | `internal/adapter/outbound/persistence/postgres` | PostgreSQL repository using `pgx/v5` (`database/sql` driver `pgx`) with parameterized SQL |
| Platform | `internal/platform/{config,database,httpserver,logger,clock,idgen}` | Env config, DB connection pool, HTTP timeouts/graceful shutdown, `slog` logger, utilities |

### HTTP API

| Method | Path | Handler behavior |
|---|---|---|
| `GET` | `/healthz` | Liveness/readiness JSON `{"status":"ok"}` |
| `POST` | `/findings` | Create a finding; requires `Content-Type: application/json`, rejects unknown fields, max 1 MiB body |
| `GET` | `/findings` | List findings ordered by `created_at DESC, id ASC` |
| `GET` | `/findings/{id}` | Fetch one finding (`404` when missing) |
| `POST` | `/findings/{id}/resolve` | Resolve an open finding (`409` if already resolved) |

Request flow:
`http.Server` → `Recoverer` → `SecurityHeaders` → `http.ServeMux` handler →
use case → domain entity validation → repository port → PostgreSQL adapter.

### Data model

`migrations/0001_create_findings.up.sql` creates `findings(id TEXT PK, title,
package_name, severity, status, created_at, updated_at)` with `CHECK`
constraints for `severity` (`critical|high|medium|low|info`) and `status`
(`open|resolved`), plus `idx_findings_severity_status`. The app requires
`DATABASE_URL` at startup and connects before serving HTTP; migrations are
applied separately (`make db-migrate-up` locally; `migrate` Job in-cluster).

## 4. Delivery flow

1. **Build & scan (Jenkins):** Checkout → Gitleaks secret scan →
   `go test -race` + coverage → SonarQube SAST → Docker build → Trivy image
   scan. The GHCR push stage is allowed only on `main` with
   `SKIP_PUSH=false` and credential `ghcr-credentials`.
2. **Artifact:** distroless non-root image tagged from the commit SHA; pushed
   to private GHCR.
3. **GitOps source of truth:** `deploy/argocd/application.yaml` syncs `main`
   path `deploy/helm/secure-api` with Helm release name `secure-api` into
   namespace `secure-cicd-lab`. Helm values in the Application pin
   `image.tag`, `imagePullSecrets: [ghcr-pull]` and
   `database.existingSecret: secure-api-db`.
4. **Admission & rollout:** ArgoCD applies the Helm-rendered objects; Kyverno
   validates new/updated Pods (4 `Deny` policies); Deployment rolls out with
   `maxUnavailable: 0` / `maxSurge: 1`; kubelet readiness/liveness probes hit
   `/healthz`.
5. **Reconciliation:** ArgoCD automated sync with `prune: true` and
   `selfHeal: true`, retry 5 (10s backoff ×2, max 3m), foreground pruning and
   the `resources-finalizer.argocd.argoproj.io` finalizer.

Update flow for a new application revision: build/push a new image tag → update
`image.tag` in `deploy/argocd/application.yaml` on a feature branch → PR into
`main` → ArgoCD syncs.

## 5. Reliability & failure behavior

- **Probes:** `/healthz` liveness and readiness; initial delays 5s/2s.
- **Rollout:** `maxUnavailable: 0` keeps capacity; `revisionHistoryLimit: 3`
  supports rollback; ConfigMap change has a checksum annotation.
- **Read-only filesystem:** app writes only under `/tmp` (emptyDir, 16Mi
  limit); the binary is static and needs no shell.
- **Startup dependency:** the app exits if PostgreSQL is unreachable
  (`DATABASE_URL` required); migrations must run before the first rollout.
- **Database:** PostgreSQL 16 with a `local-path` PVC on a single node; no
  backups or HA — acceptable for the local lab, not for production.
- **GitOps recovery:** ArgoCD retries failed syncs; manual drift is reverted
  when `selfHeal` is enabled (drift/prune drill is still to be recorded).

## 6. Scope boundaries

The chart intentionally does **not** deploy PostgreSQL or run migrations.
Secrets (`secure-api-db`, `ghcr-pull`, ArgoCD repo credential) are created
out-of-band and never committed. ArgoCD and Kyverno are installed via Helm
manually in this lab; only the application chart is managed by ArgoCD. See
[`docs/security-controls.md`](../security-controls.md) for control gaps and
production hardening steps.
