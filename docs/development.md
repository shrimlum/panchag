# Development & operations

## Local run (preferred)

Podman (or Docker Compose) builds the Swiss Ephemeris image and sets `REQUIRE_SWISS=true`:

```bash
cp .env.example .env   # AUTH_DISABLED=true for smoke without an IdP
make smoke             # compose-up + /live /ready + sample /v1 call
make cache-warm        # optional: prefill Redis with diaspora hub festivals (current+next year)
make compose-down
```

API: `http://localhost:8080`. Compose also starts an OpenTelemetry collector (`deploy/otel-collector.yaml`).

See [caching.md](caching.md) for cache layers and first-deploy warm/verify.

### Host alternatives

```bash
# Fake ephemeris (dev only — not the production path)
go run ./cmd/api

# Host Swiss (after ./scripts/setup-swisseph.sh)
export AUTH_DISABLED=true
export REQUIRE_SWISS=true
export SE_EPHE_PATH=./third_party/swisseph/ephe
make run-swiss
```

Swiss setup: [third_party/swisseph.README.md](../third_party/swisseph.README.md).

## Tests & checks

```bash
go test ./...          # unit tests (fake ephemeris; no CGO; no OTel deps linked)
go test ./internal/api -run 'Handler|Smoke'   # full Handler stack (auth, inflight, body) + httptest smoke
make swiss-test        # CGO + SE_EPHE_PATH (same idea as CI `swiss` job)
# Optional OpenTelemetry (OTLP): build/run with -tags otel (required if OTEL_ENABLED=true)
make govulncheck
```

CI ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)): parallel `test` (unit + govulncheck + golangci-lint), `swiss`, and `image` (Dockerfile build, no push).

## Configuration

```bash
cp .env.example .env   # local only; gitignored
# Real process env always overrides .env
```

**Production:** set env in the platform (do not rely on `.env`). Keep the API private; TLS at the edge.

| Variable | Default | Notes |
|----------|---------|--------|
| `HTTP_ADDR` | `:8080` | Listen address |
| `AUTH_DISABLED` | `false` | Dev only; when `false`, OIDC M2M is required |
| `OIDC_ISSUER` | — | Required when auth on |
| `OIDC_JWKS_URL` | discovery | JWKS URL (or OIDC discovery) |
| `API_AUDIENCE` | — | Required `aud` |
| `API_ALLOWED_CLIENTS` | — | Comma-separated M2M client IDs |
| `AUTH_M2M_*` | see `.env.example` | Grant-type / client claim policy |
| `REQUIRE_SWISS` | `false` | Fail boot without Swiss Ephemeris |
| `SE_EPHE_PATH` | — | Swiss ephe directory |
| `HTTP_*_TIMEOUT_SECONDS` | see `.env.example` | Server / request / shutdown timeouts |
| `HTTP_MAX_BODY_BYTES` | `65536` | POST body cap |
| `HTTP_MAX_INFLIGHT` | `64` | Concurrency limit |
| `API_MAX_RANGE_DAYS` | `366` | Max span for `EventsService/ListEvents` and `ListEclipses` |
| `CACHE_TTL_SECONDS` | `60` | `0` disables HTTP GET response cache |
| `CACHE_MAX_ENTRIES` | `2048` | In-memory GET cache size |
| `COMPUTE_CACHE_ENABLED` | `true` when Redis set | Shared daily panchang/muhurta cache |
| `COMPUTE_CACHE_TTL_SECONDS` | `86400` | Compute cache TTL (deterministic data) |
| `REDIS_URL` | — | Standalone Redis (`redis://host:6379/0`) |
| `REDIS_CLUSTER_ADDRS` | — | Comma-separated Redis Cluster nodes (production; needs 3+ masters) |
| `REDIS_DIAL_TIMEOUT_SECONDS` | `5` | Boot-time Redis ping timeout; API starts without cache if unreachable |
| `FESTIVAL_RULES` / `FESTIVAL_RULES_DIR` | `data/festivals` | Festival catalog |
| `NOMINATIM_USER_AGENT` | Mangalmiti/1.0… | OSM policy |
| `NOMINATIM_TIMEOUT_SECONDS` | `15` | Outbound timeout |
| `OTEL_ENABLED` | `false` | Enable OTLP traces + metrics (**requires** binary built with `-tags otel`) |
| `OTEL_SERVICE_NAME` | `panchang-api` | Resource service.name |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | — | `host:4318` or `http://host:4318` |
| `OTEL_EXPORTER_OTLP_INSECURE` | `true` | Skip TLS to collector (local) |

Full comments: [`.env.example`](../.env.example).

### OAuth M2M

1. Use OAuth2 **client_credentials** against your IdP.
2. Request audience = `API_AUDIENCE`.
3. Use a confidential client listed in `API_ALLOWED_CLIENTS`.
4. Send `Authorization: Bearer <access_token>` on every `/panchang.v1.*` RPC.
5. Do **not** forward end-user login tokens to this API.

## Packaging & deploy

- **Dockerfile** — multi-stage Swiss build, non-root, `REQUIRE_SWISS=true`.
- **Compose** — API + OTel collector; forces Swiss.
- **Collector** — [`deploy/otel-collector.yaml`](../deploy/otel-collector.yaml); prod forward example [`deploy/otel-collector-prod.yaml`](../deploy/otel-collector-prod.yaml).
- **Kubernetes** — [`deploy/k8s/`](../deploy/k8s/).

## Architecture notes

- Domain packages depend on `ephemeris` interfaces; Swiss CGO lives in `internal/ephemeris/swe`.
- Fake ephemeris backs default tests.
- Auth is middleware-injected (`internal/auth`); knobs from `internal/config`.
- HTTP lives in one package (`internal/api`): `server.go` registers routes; `handlers_*.go` group handlers by domain; `parse.go` / `respond.go` / `errors.go` hold shared helpers (see [architecture/DESIGN.md](architecture/DESIGN.md) §10).

Diagrams and decisions: [architecture/](architecture/).
