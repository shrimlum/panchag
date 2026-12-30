# Kubernetes deploy notes

## Prerequisites

- Image built from repo root Dockerfile (`-tags swiss`, ephe + `data/` embedded):
  `podman build --no-cache --build-arg SOURCE_COMMIT=$(git rev-parse HEAD) -t panchang-api:latest .`
  (`SOURCE_COMMIT` makes the AGPL source link point at the deployed commit; build from a clean, pushed tree)
- OIDC M2M settings in a Secret (see [`secret.example.yaml`](secret.example.yaml))
- In-cluster or sidecar OTel collector reachable at `OTEL_EXPORTER_OTLP_ENDPOINT` (default `otel-collector:4318`)
- TLS terminated at Ingress / Gateway; keep this Service `ClusterIP` (BFF-only)

## Apply

```bash
# Create secret (edit values first)
kubectl apply -f secret.example.yaml

kubectl apply -k .
# or: kubectl apply -f api.yaml
```

## First deploy: cache warm

After the API Deployment is Ready, prefill Redis with festival dailies for cities in [`data/cache-warm-cities.tsv`](../../data/cache-warm-cities.tsv) (current + next Gregorian year) and verify key count:

```bash
# Secret must include REDIS_URL and (when auth is on) CACHE_WARM_TOKEN (M2M Bearer).
# Keep ConfigMap synced with data/cache-warm-cities.tsv when the city list changes.
kubectl apply -f cache-warm-cities-configmap.yaml
kubectl apply -f cache-warm-job.yaml
kubectl wait --for=condition=complete job/panchang-cache-warm --timeout=8h
```

Do not gate Pod `/ready` on this Job. See [docs/caching.md](../../docs/caching.md).

## Probes and resources

| Probe | Path |
|-------|------|
| Liveness | `GET /live` |
| Readiness | `GET /ready` |

Default requests/limits: 250m–2 CPU, 256Mi–1Gi RAM (Swiss CGO + festival/month work). Tune under load.

## Networking

- Do not expose the API Service publicly; only the BFF should call `/v1` with M2M Bearer tokens.
- Point Ingress at the BFF, not `panchang-api`.
- [`networkpolicy.yaml`](networkpolicy.yaml) allows ingress from the BFF label and from any pod in the same namespace (in-ns probes/jobs). Cross-namespace kubelet probing depends on CNI; do not open `0.0.0.0/0`.
- OTLP to an in-cluster collector is a trust-boundary hop (`OTEL_EXPORTER_OTLP_INSECURE` in `api.yaml`); prefer mesh/mTLS when leaving the namespace.
