# Architecture

Alidade has a Go control plane and a Rust data-plane worker. The split is
deliberate: Kubernetes and Git glue belong in Go, while high-volume billing
ingestion belongs in Rust.

## Data flow

```
Azure Cost Export ──► Blob Storage ──► alidade-ingest (Rust) ──/costs──┐
                                          │ /metrics                   │
                                          ▼                           ▼
                                   Prometheus ◄──── alidade-operator (Go)
                                                        │      │
                              PromQL (usage) ───────────┘      │ PR
                                   workload specs            ▼
                                                        Forgejo repo
                                                              │
                                                     Argo CD / Flux ──► cluster

alidade (CLI) ──► reads CRs + ingest ──► reports, diffs, TTL management
```

## Responsibilities

| Component | Owns | Does not own |
|---|---|---|
| `alidade-operator` | CRDs, reconcile, PromQL, recommendations | live workload mutation |
| `alidade` CLI | read-only reporting, TTL inspection | cluster writes |
| `alidade-ingest` | Azure export parsing, normalization, cost series | Kubernetes access |
| `alidade-ttl` | namespace expiry | other deletes |

## Design decisions

1. **GitOps-native remediation.** The operator never patches running
   workloads. Recommendations become pull requests against the repository that
   owns the manifests, so Argo CD / Flux stays authoritative.
2. **Advisory by default.** `spec.dryRun` defaults to true. Only namespaces
   carrying `alidade.io/expires-at` are reaped automatically, and the reaper
   runs under a separate ServiceAccount with namespace `delete` rights.
3. **Proportional allocation.** Azure exports cost per Azure resource, not per
   namespace. Alidade allocates cluster cost by request-hours and reports the
   remainder as `cluster-overhead`. See `docs/attribution.md`.
4. **Missing data is neutral.** If Prometheus returns nothing, the reconciler
   treats usage as equal to the current request rather than recommending a
   cut.
5. **Single cluster in v0.** Multi-cluster fan-out is a v0.2 concern.

## CRDs

- `CostPolicy` (cluster-scoped): Prometheus URL, thresholds, lookback,
  allocation strategy, GitOps target, TTL default.
- `RightsizingRecommendation` (namespaced): target workload, current and
  recommended requests, confidence, estimated savings, status.

TTL is an annotation (`alidade.io/expires-at`) rather than a CRD, to keep the
surface area small.

## Contract

`contracts/cost/v1/cost.proto` is the source of truth between the Rust ingest
service and the Go consumers. Costs are decimal strings, never floats, so
rounding never silently loses money. Code generation (`buf generate`) is a
v0.1 task; the Go operator and CLI consume the HTTP `/costs` endpoint today,
and `/metrics` is scraped for ingest health.

## Out of scope for v0

Multi-cluster, forecasting, a UI, a Terraform provider, and automated
rightsizing of live objects. The recommendation object is deliberately
reviewable.
