# Local demo runbook

End-to-end local setup for the DevSecOps lab: application → Jenkins/SonarQube
CI stack → K3s (k3d) → external Postgres → Kyverno → ArgoCD.

Verified tool versions: Go 1.26, Docker Compose, Jenkins `2.541.3`, SonarQube
Community Build `26.12`, k3d `v5.9.0` (K3s `v1.35.5+k3s1`), Helm, Kyverno
`v1.20.0` (chart `3.10.0`), ArgoCD `v3.2.1` (chart `argo-cd 9.1.7`).

**Never commit real tokens, passwords or kubeconfig.** Examples below use
placeholders.

## 1. Run the API locally

Prerequisites: Go 1.26, Docker, `make`.

```sh
cp configs/.env.example configs/.env
make db-migrate-up      # Postgres 16 on localhost:5433 + migrations
make run                # API on localhost:8080

curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/findings

make check              # gofmt check + go vet + unit tests
make test-cover         # tests + coverage.out + coverage.html
make test-integration   # opt-in Testcontainers PostgreSQL test
make scan-secrets       # Gitleaks over git history
make docker-build TAG=local && make scan-image TAG=local
```

`configs/.env` is git-ignored; only dummy values in `configs/.env.example` are
tracked.

## 2. Local Jenkins + SonarQube stack

```sh
make ci-up       # build/start Jenkins :8085 + SonarQube :9000, wait until healthy
make ci-build    # trigger the Jenkinsfile pipeline for the current branch
make ci-down     # stop stack, keep volumes
make ci-reset    # stop stack and delete CI volumes
```

Default local credentials (demo only, override via environment):

| Service | URL | User | Password |
|---|---|---|---|
| Jenkins | http://localhost:8085 | `admin` (`JENKINS_ADMIN_USER`) | `admin` (`JENKINS_ADMIN_PASSWORD`) |
| SonarQube | http://localhost:9000 | `admin` | `SonarLocal123!` (`SONAR_ADMIN_PASSWORD`) |

`make ci-up` passes the current git branch (`JENKINS_GIT_BRANCH`) and the
Docker socket (`DOCKER_SOCK`; on macOS `/run/host-services/docker.proxy.sock`).
The Jenkins job builds the repository mounted at
`/src/secure-cicd-gitops-lab` on that branch. Pipeline stages:
`Checkout → Secret scan (Gitleaks) → Test (go test -race) → SAST (SonarQube) →
Build image → Scan image (Trivy) → Push image (main only)`.

`docker-compose.ci.yml` sets `SKIP_PUSH: "true"` by default. To push from
Jenkins, run on `main`, add a Jenkins username/password credential with ID
`ghcr-credentials` (GitHub username + PAT with `write:packages`), and override
`SKIP_PUSH=false`. For this demo the image was pushed separately (step 6).

## 3. K3s cluster with k3d

```sh
k3d cluster create secure-cicd-lab --wait
kubectl config use-context k3d-secure-cicd-lab
kubectl get nodes
```

The demo ran single-node (arm64) on k3d. For a multi-arch image import during
local development, see `k3d image import` in the k3d docs; the GitOps path
below pulls the image from GHCR instead.

## 4. External PostgreSQL + migrations

The Helm chart intentionally does **not** deploy PostgreSQL. In the demo, an
external database lives in namespace `secure-api-db`:

- Deployment `secure-api-postgres` (`postgres:16-alpine`, 1/1)
- Service `secure-api-postgres:5432` (ClusterIP)
- PVC `postgres-data` (1 Gi, `local-path`)
- Job `migrate` (`migrate/migrate:v4.18.3`, completed) applying `migrations/`

Provision PostgreSQL separately (or use your local `docker-compose.yml`
instance for a quick test), apply `migrations/0001_create_findings.up.sql`
before the first rollout, and create the application database Secret:

```sh
kubectl create namespace secure-cicd-lab --dry-run=client -o yaml | kubectl apply -f -
kubectl -n secure-cicd-lab create secret generic secure-api-db \
  --from-literal=DATABASE_URL='postgres://postgres:postgres@secure-api-postgres.secure-api-db.svc.cluster.local:5432/findings?sslmode=disable' \
  --dry-run=client -o yaml | kubectl apply -f -
```

Replace the URL with your real credentials; the value above is the local demo
default. The Helm chart reads `DATABASE_URL` from `database.existingSecret:
secure-api-db`, so no database URL is committed to Git.

## 5. Kyverno policies

```sh
helm repo add kyverno https://kyverno.github.io/kyverno/
helm repo update kyverno
helm upgrade --install kyverno kyverno/kyverno -n kyverno \
  --create-namespace --version 3.10.0 --wait

kubectl apply -f deploy/k3s/kyverno/
kubectl get validatingpolicy
```

All four policies target Pods in namespace `secure-cicd-lab` with `Deny`:
`disallow-latest-tag`, `require-pod-hardening`, `require-resource-limits`,
`require-health-probes`.

## 6. Push image to GHCR (private)

Create a GitHub PAT with read access to the repo and package permissions.

- Classic token: `repo`, `read:packages`, `write:packages` (only add
  `write:packages` where pushing).
- Fine-grained token: repository Contents read + Packages read/write as needed.

```sh
export GH_USER=<github-user>
export GH_PAT='<github-pat>'   # never put this in a file tracked by Git

echo "$GH_PAT" | docker login ghcr.io -u "$GH_USER" --password-stdin
docker build -t "ghcr.io/phiendev/secure-cicd-gitops-lab:<tag>" .
docker push "ghcr.io/phiendev/secure-cicd-gitops-lab:<tag>"
```

The image package is private. Create the pull secret in the app namespace:

```sh
kubectl -n secure-cicd-lab create secret docker-registry ghcr-pull \
  --docker-server=ghcr.io \
  --docker-username="$GH_USER" \
  --docker-password="$GH_PAT" \
  --dry-run=client -o yaml | kubectl apply -f -
```

Then set the same tag in `deploy/argocd/application.yaml` under
`spec.source.helm.values`:

```yaml
image:
  tag: "<tag>"
```

Commit the change on a feature branch, merge into `main`; ArgoCD syncs from
`main`. The chart also supports pinning `image.digest`.

## 7. Install ArgoCD and sync the Application

```sh
helm repo add argo https://argoproj.github.io/argo-helm
helm repo update argo
helm upgrade --install argocd argo/argo-cd -n argocd \
  --create-namespace --version 9.1.7 --wait
```

Give ArgoCD read access to the private GitHub repo (repository credential):

```sh
export GH_USER=<github-user>
export GH_PAT='<github-pat>'

kubectl -n argocd create secret generic secure-cicd-gitops-lab-repo \
  --from-literal=type=git \
  --from-literal=url=https://github.com/phiendev/secure-cicd-gitops-lab.git \
  --from-literal=username="$GH_USER" \
  --from-literal=password="$GH_PAT" \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl -n argocd label --overwrite secret secure-cicd-gitops-lab-repo \
  argocd.argoproj.io/secret-type=repository
```

Apply the Application and watch it sync:

```sh
kubectl apply -f deploy/argocd/application.yaml
kubectl -n argocd get application secure-cicd-gitops-lab -o wide
kubectl -n argocd get application secure-cicd-gitops-lab -w
```

Access the ArgoCD UI/API:

```sh
kubectl -n argocd port-forward svc/argocd-server 8080:443
# UI: https://localhost:8080 (user admin)
argocd admin initial-password -n argocd
# or: kubectl -n argocd get secret argocd-initial-admin-secret \
#       -o jsonpath='{.data.password}' | base64 -d
```

Do not commit the ArgoCD password or PATs. ArgoCD auto-syncs, prunes and
self-heals the Helm chart from `main`; GHCR pulls use `ghcr-pull`, and the app
reads `DATABASE_URL` from `secure-api-db`.

## 8. Verify

```sh
kubectl -n argocd get application secure-cicd-gitops-lab \
  -o jsonpath='{.status.sync.status} {.status.health.status} {.status.sync.revision}{"\n"}'

kubectl -n secure-cicd-lab get deploy,po,svc,netpol,sa,secret
kubectl -n secure-api-db get deploy,svc,pvc,pod
kubectl get validatingpolicy

kubectl -n secure-cicd-lab port-forward svc/secure-api 18080:80 &
curl -fsS http://localhost:18080/healthz
curl -fsS http://localhost:18080/findings
```

Expected: Application `Synced Healthy`; `secure-api` pod `1/1 Running`; all four
Kyverno policies `READY=true`; `/healthz` returns `{"status":"ok"}`. Expected
evidence is recorded in [`docs/evidence.md`](../evidence.md).

## 9. Teardown

```sh
k3d cluster delete secure-cicd-lab     # deletes the K3s namespaces, app, Postgres PVC, cluster Secrets
make ci-down                           # keep CI volumes; make ci-reset deletes them
make db-down                           # stop local Postgres container
```

After deleting the cluster, re-run steps 3–7 (including external Postgres,
`secure-api-db`, `ghcr-pull` and the ArgoCD repo Secret) before expecting ArgoCD
to sync.

## Troubleshooting

| Symptom | Check |
|---|---|
| ArgoCD `OutOfSync` / `ImagePullBackOff` | Repository Secret `secure-cicd-gitops-lab-repo` and `ghcr-pull` exist; image tag exists in GHCR and matches `image.tag` |
| Pod rejected by admission | Read the Kyverno error; policy list under `deploy/k3s/kyverno/`; pod must be in `secure-cicd-lab` |
| App CrashLoopBackOff | `kubectl -n secure-cicd-lab logs deploy/secure-api`; verify `secure-api-db` Secret and PostgreSQL reachability/migrations |
| Jenkins cannot reach Docker | Check `DOCKER_SOCK` used by `make ci-up` and Docker daemon is running |
| Jenkins pipeline fails at SAST | Ensure SonarQube is healthy and `sonar-init` created the `sonar-token` credential |
| Port already in use | Local ports used: `5433`, `8085`, `9000`; port-forwards `8080` (ArgoCD), `18080` (API) |
