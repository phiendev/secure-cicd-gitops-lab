# Demo & verification evidence

Screenshots and command outputs captured from the local demo environment:

- **Cluster:** K3s `v1.35.5+k3s1` via k3d (`secure-cicd-lab`, single node, arm64)
- **Delivery:** ArgoCD `v3.2.1` (Helm chart `argo-cd` `9.1.7`), Kyverno `v1.20.0`
- **CI stack:** Jenkins `2.541.3`, SonarQube Community Build `26.12`, Postgres 16
- **Application:** Go API (`findings`) in `secure-cicd-lab` namespace
- **Captured:** 2026-12-19

## 1. CI security pipeline — Jenkins

Jenkins build `#6` of `secure-cicd-gitops-lab` finished `SUCCESS` (1 min 46 sec)
at commit `6d4175811a133b991d1b26736fdc2429f7dd5c8f`.

![Jenkins build #6 SUCCESS](assets/jenkins-build-success.png)

Pipeline stages and results from the build console:

| Stage | Tool | Result |
|---|---|---|
| Checkout | Git | commit `6d41758` |
| Secret scan | Gitleaks `v8.30.1` | `no leaks found` |
| Test | `go test -race ./...` | PASS; handler 91.1%, usecase 89.7%, entity 93.3%, router 100%, valueobject 86.7%, config 92.9% |
| SAST | SonarQube scanner `12.5` | analysis published, Quality Gate **Passed** |
| Build image | Docker multi-stage | distroless non-root image `ghcr.io/phiendev/secure-cicd-gitops-lab:6d4175811a13` |
| Scan image | Trivy `0.77.0` | **0 vulnerabilities** (Debian 12.15 base + Go binary) |
| Push image | GHCR | skipped on feature branch (`SKIP_PUSH=true`); enabled for `main` |

## 2. Static analysis — SonarQube

Project `secure-cicd-gitops-lab` (Go + Docker): **840 lines of code**,
Quality Gate **Passed**, **0 issues**, **0 security issues**, **51.7% coverage**,
**0.0% duplication**.

![SonarQube project health dashboard](assets/sonarqube-overview.png)

## 3. GitOps delivery — ArgoCD + K3s

ArgoCD Application `secure-cicd-gitops-lab` (namespace `argocd`) tracks
`main` / `deploy/helm/secure-api` with automated sync, prune and self-heal.

![ArgoCD application Synced and Healthy](assets/argocd-synced.png)

Verified state:

```text
sync=Synced health=Healthy revision=3c258908cdd1f366c58edf35e5f476161dbff4f5
image: ghcr.io/phiendev/secure-cicd-gitops-lab:823c42c926c1
pod:   secure-api-698c4f7746-5ghbl   1/1   Running
```

The private GHCR image is pulled with `imagePullSecrets: ghcr-pull`; the
database credentials come from the pre-created `secure-api-db` Secret
(`database.existingSecret`). Neither secret is stored in Git.

The Application tree shows the Helm-managed resources synced on the cluster:
`ConfigMap/secure-api-config`, `Service/secure-api`, `ServiceAccount/secure-api`,
`Deployment/secure-api` (revision 2), `NetworkPolicy/secure-api`,
ReplicaSets and the running pod.

## 4. Admission guardrails — Kyverno

Four cluster `ValidatingPolicy` resources (Kyverno v1.20 `policies.kyverno.io/v1`)
target the `secure-cicd-lab` namespace with `validationActions: [Deny]`:

```text
NAME                      READY   ACTION
disallow-latest-tag       true    [Deny]
require-health-probes     true    [Deny]
require-pod-hardening     true    [Deny]
require-resource-limits   true    [Deny]
```

The live `secure-api` pod passes all four policies:

```text
$ kyverno apply deploy/k3s/kyverno --resource live-pod.yaml
Applying 4 policy rule(s) to 1 resource(s)...
pass: 4, fail: 0, warn: 0, error: 0, skip: 0
```

A test pod using `:latest`, missing hardening/limits/probes is rejected by the
admission webhook; a hardened pod is admitted, while pods outside the namespace
are skipped by policy scope.

## 5. Runtime health check

With `kubectl -n secure-cicd-lab port-forward svc/secure-api 18080:80`:

```text
$ curl -fsS http://localhost:18080/healthz
{"status":"ok"}

$ curl -fsS http://localhost:18080/findings
{"findings":[{"id":"6277890e63ee5989bafc60a33a4ec68e","title":"K3s demo finding","package":"example/pkg","severity":"high","status":"open","created_at":"2026-12-18T13:28:03.619771Z","updated_at":"2026-12-18T13:28:03.619771Z"}]}
```

The data is persisted in the external Postgres 16 instance in namespace
`secure-api-db` (PVC-backed); migrations were applied with the `migrate` Job.

## Reproduce

```sh
make ci-up && make ci-build        # Jenkins pipeline (UI :8085, SonarQube :9000)
make helm-lint && make helm-template
kubectl apply -f deploy/argocd/application.yaml
kubectl -n argocd get application secure-cicd-gitops-lab -o wide
kubectl -n secure-cicd-lab get deploy,po,svc,netpol
```

See the repo [README](../README.md) for prerequisites, cluster bootstrap,
private repo/GHCR secret setup and ArgoCD access.

## Scope notes

- Jenkins build `#6` ran on a feature branch, so the `Push image` stage was
  skipped; the image was pushed to GHCR separately for the ArgoCD sync.
- ArgoCD automated sync is verified; a deliberate drift (self-heal) and prune
  drill is not yet recorded.
- API authentication, DAST, runtime monitoring and production hardening are out
  of scope for this local lab. See
  [security controls](security-controls.md) for the full gap list and
  [architecture overview](architecture/overview.md) for diagrams.
