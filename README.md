# Alidade

**Take an accurate bearing on Kubernetes cost and capacity.**

Alidade is a GitOps-native cost and capacity operator for Kubernetes. A Go
control plane compares what workloads *request* against what they actually
*use* (via Prometheus), then opens reviewed pull requests against Forgejo to
right-size them — it never patches live objects. A Rust ingest service turns
Azure Cost Management exports into cluster spend, which Alidade allocates back
to namespaces. Ephemeral namespaces get an opt-in TTL reaper.

> Status: v0 scaffold. Nothing is committed yet. The design is captured in
> `docs/`.

## Why

In a GitOps shop, any tool that mutates running workloads is fighting the
reconciler. Alidade computes and proposes through pull requests, and only acts
directly on things Git does not own (annotated ephemeral namespaces).

## Components

| Component | Language | Responsibility |
|---|---|---|
| `alidade-operator` | Go | CRDs, reconcile loop, PromQL queries, recommendations |
| `alidade` (CLI) | Go | Human-facing reports and TTL management |
| `alidade-ingest` | Rust | Azure export ETL, normalization, cost series |
| `alidade-ttl` | Go | Opt-in namespace expiry (separate RBAC) |

## Layout

```
api/v1alpha1/        CRD types and deepcopy
cmd/operator/        Controller manager
cmd/alidade/         CLI (cobra)
internal/controller/ CostPolicy reconciler
internal/promql/     Minimal Prometheus HTTP client
internal/attribution/ Proportional cost allocation
internal/ttl/        Namespace expiry logic
contracts/cost/v1/   Protobuf contract (source of truth)
ingest/              Rust Azure-export ETL service
config/              CRDs and RBAC
charts/alidade/      Helm chart
docs/                Architecture, attribution, signing
testdata/            Azure export fixtures
```

## Quickstart

```sh
make build        # go build ./...
make test         # go test ./...
make rust-check   # cargo check in ingest/
make helm-lint    # helm lint charts/alidade
make install-crds # kubectl apply -f config/crd/bases
```

Apply a sample policy:

```sh
kubectl apply -f config/samples/costpolicy.yaml
```

## Configuration

Alidade is configured through a cluster-scoped `CostPolicy`:

```yaml
apiVersion: alidade.example.com/v1alpha1
kind: CostPolicy
metadata:
  name: default
spec:
  prometheusURL: http://prometheus-server.monitoring.svc:9090
  lookbackWindow: 168h
  cpuThresholdPercent: 50
  memoryThresholdPercent: 50
  allocationStrategy: requests
  dryRun: true
  ttlDefault: 72h
  gitops:
    provider: forgejo
    url: https://git.example.com
    repository: platform/deploy
    branch: main
    path: clusters/prod
    tokenSecret: alidade-forgejo
    tokenSecretKey: token
```

## Signing

See `docs/signing.md` for the YubiKey / SSH commit-signing setup.
