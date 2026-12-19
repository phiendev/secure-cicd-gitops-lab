# Secure CI/CD & GitOps Lab — DevSecOps

A hands-on DevSecOps portfolio project: a Go `findings` API delivered through a
hardened pipeline from commit to Kubernetes.

**Gitleaks → `go test -race` → SonarQube SAST → distroless image → Trivy image scan → private GHCR → ArgoCD GitOps → Kyverno admission → K3s**

Validated locally on K3s `v1.35.5` (k3d), ArgoCD `v3.2.1`, Kyverno `v1.20.0`,
Jenkins `2.541.3` and SonarQube Community Build `26.12`.

Docs: [Architecture](docs/architecture/overview.md) ·
[Security controls](docs/security-controls.md) ·
[Demo evidence](docs/evidence.md) ·
[Local runbook](docs/runbooks/local-demo.md)

## DevSecOps highlights

- **Shift-left security gates** — Jenkins runs Gitleaks secret scan,
  `go test -race` with coverage, SonarQube SAST/Quality Gate and Trivy image
  scan. Build `#6` passed with **no leaks**, **0 SonarQube issues** and
  **0 HIGH/CRITICAL vulnerabilities**.
- **Supply-chain controls** — multi-stage distroless image running as non-root,
  private GHCR with `imagePullSecrets`, image tag pinned in the GitOps manifest
  (digest supported), no credentials committed to Git.
- **Kubernetes pod hardening** — non-root UID `65532`, read-only root
  filesystem, all Linux capabilities dropped, `RuntimeDefault` seccomp, service
  account token automount disabled, probes, resource requests/limits and an
  ingress NetworkPolicy.
- **Policy as code** — four Kyverno `ValidatingPolicy` guards (`Deny`) enforce
  immutable image tags, pod hardening, resource limits and `/healthz` probes.
  The live pod passes **4/4**; non-compliant test pods are rejected.
- **GitOps delivery** — ArgoCD syncs the Helm chart from private GitHub `main`
  into K3s with automated sync, prune and self-heal. The application is
  **Synced / Healthy**.
- **Evidence first** — screenshots and command outputs are recorded in
  [`docs/evidence.md`](docs/evidence.md).

## Security pipeline

```mermaid
flowchart LR
    dev["Developer commit / PR"] --> git["Private GitHub repo"]
    git --> ci

    subgraph ci["Jenkins CI security gates"]
        direction TB
        gitleaks["Gitleaks secret scan"] --> test["go test -race"]
        test --> sonar["SonarQube SAST + Quality Gate"]
        sonar --> build["Docker build: distroless non-root"] --> trivy["Trivy image scan"]
    end

    trivy -->|"push on main (optional)"| ghcr["Private GHCR image"]
    git --> argo["ArgoCD Application"]
    ghcr --> argo
    argo -->|"Helm chart: deploy/helm/secure-api"| k3s["K3s cluster"]

    subgraph k3s["Namespace secure-cicd-lab"]
        kyverno["Kyverno admission: 4 Deny policies"] --> api["secure-api pod (hardened)"]
    end

    api --> pg[("PostgreSQL 16 external")]
```

## Demo evidence

Full screenshots, outputs and reproduction notes: [`docs/evidence.md`](docs/evidence.md).

**CI security pipeline — Jenkins build #6 `SUCCESS`** (Gitleaks, `go test -race`, SonarQube, Trivy)

![Jenkins build #6 SUCCESS](docs/assets/jenkins-build-success.png)

**SAST / Quality Gate — SonarQube passed, 0 issues, 51.7% coverage**

![SonarQube project health dashboard](docs/assets/sonarqube-overview.png)

**GitOps delivery — ArgoCD `Synced` / `Healthy` on `main`**

![ArgoCD application Synced and Healthy](docs/assets/argocd-synced.png)

## Security controls

| Layer | Key controls | Details |
|---|---|---|
| Code & API | Clean/DDD/Hexagonal boundaries, domain validation, JSON content-type check, 1 MiB body limit, strict JSON decoding, security headers, panic recovery, conservative HTTP timeouts, parameterized SQL | [`docs/security-controls.md`](docs/security-controls.md) |
| CI gates | Gitleaks secret scan, `go test -race`, SonarQube Quality Gate, Trivy HIGH/CRITICAL image scan with `exit-code: 1` | [`docs/evidence.md`](docs/evidence.md) §1–2 |
| Supply chain | Distroless non-root runtime, multi-stage build, private GHCR + pull secret, pinned image tag/digest support, no secrets in Git | [`docs/evidence.md`](docs/evidence.md) §1/3 |
| Kubernetes runtime | Non-root, read-only root FS, drop ALL, no privilege escalation, `RuntimeDefault` seccomp, no SA token, probes, limits, ingress NetworkPolicy | [`deploy/helm/secure-api`](deploy/helm/secure-api) |
| Admission / policy as code | Kyverno `ValidatingPolicy` `Deny`: no `:latest`, pod hardening, resource limits, `/healthz` liveness+readiness probes | [`deploy/k3s/kyverno`](deploy/k3s/kyverno) |
| GitOps & secrets | ArgoCD auto-sync/prune/self-heal, private repo credential, external DB/image pull secrets created out-of-band, PAT-based access | [`deploy/argocd/application.yaml`](deploy/argocd/application.yaml) |

The full control matrix, evidence mapping and residual risks are in
[`docs/security-controls.md`](docs/security-controls.md).

## CI/CD pipeline (Jenkins)

```sh
make ci-up       # Jenkins http://localhost:8085, SonarQube http://localhost:9000
make ci-build    # trigger the Jenkinsfile pipeline
```

| Stage | Tool / control | Build #6 result |
|---|---|---|
| Secret scan | Gitleaks `v8.30.1` | `no leaks found` |
| Test | `go test -race ./...` with coverage | PASS |
| SAST | SonarQube scanner `12.5` | Quality Gate **Passed**, 0 issues, 51.7% coverage |
| Build image | Docker multi-stage | distroless non-root `ghcr.io/phiendev/secure-cicd-gitops-lab:<sha>` |
| Scan image | Trivy `0.77.0` (vuln + secret, HIGH/CRITICAL) | **0 vulnerabilities** |
| Push image | GHCR on `main` when `SKIP_PUSH=false` and credential `ghcr-credentials` exists | skipped on feature branch |

The demo image was pushed to GHCR out-of-band for the ArgoCD sync. Local default
credentials are for the isolated demo stack only; see the
[runbook](docs/runbooks/local-demo.md).

## Kubernetes hardening & GitOps

```sh
make helm-lint
kubectl apply -f deploy/k3s/kyverno/     # 4 Kyverno ValidatingPolicy guardrails
kubectl apply -f deploy/argocd/application.yaml
```

The Helm chart (`deploy/helm/secure-api`) deploys a hardened `secure-api`
Deployment/Service/ServiceAccount/ConfigMap/NetworkPolicy. The ArgoCD Application
syncs `main:deploy/helm/secure-api` as Helm release `secure-api` into namespace
`secure-cicd-lab` with automated sync, prune and self-heal. It pins
`image.tag: "823c42c926c1"`, `imagePullSecrets: [ghcr-pull]` and
`database.existingSecret: secure-api-db`; these Secrets are created in-cluster
and never committed. Full bootstrap, private repo/GHCR setup and teardown are in
the [local runbook](docs/runbooks/local-demo.md).

## API & architecture

The application is a small Go 1.26 service (`net/http`, `pgx/v5`, PostgreSQL 16)
with Clean Architecture + DDD + Hexagonal boundaries
(`domain` ← `application` ← `adapter` / `platform`). Architecture diagrams and
trust boundaries: [`docs/architecture/overview.md`](docs/architecture/overview.md).

Endpoints: `GET /healthz`, `POST /findings`, `GET /findings`,
`GET /findings/{id}`, `POST /findings/{id}/resolve`.

## Local quick start (application)

```sh
cp configs/.env.example configs/.env
make db-migrate-up      # Postgres 16 on localhost:5433 + migrations
make run                # API on localhost:8080
make check              # gofmt check + go vet + unit tests
make scan-secrets       # Gitleaks over git history
```

Full local demo (Jenkins + SonarQube, K3s/k3d, Kyverno, ArgoCD, secrets and
teardown): [`docs/runbooks/local-demo.md`](docs/runbooks/local-demo.md).

## Key paths

```text
ci/security/              Gitleaks, SonarQube, Trivy configs
ci/jenkins/Jenkinsfile    security pipeline stages
deploy/helm/secure-api/   hardened Helm chart
deploy/k3s/kyverno/       Kyverno ValidatingPolicy guardrails
deploy/argocd/            ArgoCD Application (GitOps)
docker-compose.ci.yml     local Jenkins + SonarQube stack
docs/                     architecture, security controls, evidence, runbooks
```

## Scope & limitations

This is a local demo lab, not a production platform. Known gaps:

- API has no authentication/authorization or rate limiting; Kyverno NetworkPolicy
  restricts ingress to TCP/80 only (no source selector, no egress policy).
- Jenkins triggers locally via `make ci-build`; no GitHub webhook. GHCR push ran
  manually for this demo rather than from the Jenkins `Push image` stage.
- Single-node K3s (k3d, arm64); local demo credentials/SSO defaults.
- Not yet implemented: STRIDE threat model, DAST (OWASP ZAP), `govulncheck`
  dependency scan, image signing/SBOM, runtime detection/monitoring (Falco/ELK),
  automated backups. Kubernetes Secrets are base64 (no KMS encryption), Trivy
  ignores unfixed vulns, and base images are tag-pinned rather than digest-pinned.

Details and upgrade paths: [`docs/security-controls.md`](docs/security-controls.md).
