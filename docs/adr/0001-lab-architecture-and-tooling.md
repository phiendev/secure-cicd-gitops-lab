# ADR 0001: Local DevSecOps lab architecture and tooling

- **Status:** Accepted
- **Date:** 2026-12-18
- **Scope:** Local demo lab, not a production deployment

## Context

The project is a portfolio lab for demonstrating DevSecOps practices end to
end: secure coding, shift-left CI gates, supply-chain scanning, Kubernetes
hardening, policy-as-code admission control and GitOps delivery. It must run
locally at low cost while using standard tools and real cluster behaviour
rather than mocks.

## Decisions

1. **Go service with Clean Architecture + DDD + Hexagonal boundaries.**
   `internal/domain` has no framework imports; use cases depend on ports;
   adapters implement HTTP and PostgreSQL details. This keeps business
   validation testable and isolates framework/security concerns at the edges.
2. **Local Jenkins + SonarQube Community stack via Docker Compose.**
   Jenkins (`:8085`) runs the `Jenkinsfile` pipeline; SonarQube (`:9000`) with
   its own Postgres runs SAST. An init script creates the `sonar-token`
   credential automatically. The stack is isolated from any host Jenkins.
3. **K3s via k3d for the runtime.** Lightweight single-node Kubernetes on
   macOS/Linux, with real admission, scheduling, probes, NetworkPolicy and
   GitOps behaviour.
4. **Container security:** multi-stage build producing a static binary on
   `gcr.io/distroless/static-debian12:nonroot`; scan the built image with Trivy
   (`HIGH/CRITICAL`, `exit-code: 1`) in CI; push to private GHCR only from
   `main` when enabled.
5. **Kyverno `ValidatingPolicy` (`policies.kyverno.io/v1`, Kyverno v1.20+)
   instead of legacy ClusterPolicy.** Namespace-scoped `Deny` guardrails for
   Pods: no `:latest`, pod hardening, resource limits and `/healthz` probes.
6. **ArgoCD Application + Helm chart.** The Application tracks `main` path
   `deploy/helm/secure-api`, sets Helm release name `secure-api` and pins
   `image.tag`, `imagePullSecrets: [ghcr-pull]` and
   `database.existingSecret: secure-api-db` in `helm.values`. Automated sync,
   prune and self-heal keep the cluster aligned with Git.
7. **External PostgreSQL.** The Helm chart does not deploy the database or run
   migrations. PostgreSQL 16 runs in namespace `secure-api-db` with its own
   PVC; the migration Job runs before rollout. This keeps the app chart focused
   and models a managed/external database.
8. **Secrets out-of-band.** GitHub PATs and the database URL are created as
   Kubernetes Secrets via `kubectl` (never committed). Gitleaks scans every
   build; the only allowlist entry is the dummy `configs/.env.example`.
9. **Trivy `ignore-unfixed: true` for the local demo.** Local scan noise is
   reduced; revisit this policy for production gates.
10. **Demo image push is separate from Jenkins build #6.** The local compose
    stack defaults `SKIP_PUSH=true`; the feature-branch build skipped the push
    stage and the image was pushed to GHCR out-of-band for the ArgoCD sync.

## Consequences

- Positive: realistic end-to-end DevSecOps flow, reproducible local stack,
  clear evidence (screenshots, build logs, Kyverno checks, API responses),
  and documented security trade-offs.
- Negative / trade-offs: single-node arm64 K3s, local demo credentials, no
  API authentication, no HA/backups, no runtime detection or DAST, manual
  secrets/PAT rotation, and ArgoCD/Kyverno are installed outside ArgoCD.
- Follow-ups: automate Jenkins → GHCR push and PR gates; add authentication,
  SBOM/signing, `govulncheck`, DAST, monitoring and secret manager; validate
  drift/self-heal and prune with recorded drills. See
  [`docs/security-controls.md`](../security-controls.md).
