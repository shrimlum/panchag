# Kubernetes deploy notes

## Prerequisites

- Image built from repo root Dockerfile (`-tags swiss`, ephe + `data/` embedded):
  `podman build --no-cache -t panchang-api:latest .`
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

## Probes and resources

| Probe | Path |
|-------|------|
| Liveness | `GET /live` |
| Readiness | `GET /ready` |

Default requests/limits: 250m–2 CPU, 256Mi–1Gi RAM (Swiss CGO + festival/month work). Tune under load.

## Networking

- Do not expose the API Service publicly; only the BFF should call `/v1` with M2M Bearer tokens.
- Point Ingress at the BFF, not `panchang-api`.
