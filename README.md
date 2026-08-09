# Panchang

AGPL-3.0 Go API for Hindu panchang, festivals, and related Jyotish calculations.
Powered by [Swiss Ephemeris](https://www.astro.com/swisseph/) (free / AGPL edition).

## Status

**P0–P5 complete** (panchang → places → shadbala/ashtakavarga/match/cache).

- Default `go test` / `go run` uses a **fake ephemeris** (no CGO) for development.
- Production Swiss Ephemeris: `./scripts/setup-swisseph.sh` then `-tags swiss` (see [third_party/swisseph/README.md](third_party/swisseph/README.md)).
- Festival rules: `data/festivals/festivals.tsv` (~50+ curated incl. Nepali Teej/Dashain/Tihar names) + SQLite; import adyatithi via `go run ./cmd/festivals-import-adyatithi`. Override with `FESTIVAL_RULES` or `FESTIVAL_RULES_DIR`.
- Place search: Nominatim (`NOMINATIM_USER_AGENT` recommended); timezone via embedded tzf.
- GET response cache: `CACHE_TTL_SECONDS` (default 60; set `0` to disable).
- Drik golden fixtures: `testdata/drik/` (`go test -tags swiss ./internal/panchang -run TestDrikGoldenSwiss`).

Phase B done: classical amanta + purnimanta labels, Udaya/puurvaviddha festivals (vriddhi = first day), anga `ends_at`, Drik goldens (Delhi + Kathmandu), `/v1/events` sankranti via precise engine with names. Phase C done (lagna/eclipses/match cancellations/light shadbala). Next: fuller BPS shadbala; named Amavasya catalog; BS forecast wired to live AD↔BS.

## License

**AGPL-3.0**. Source must remain available to network users of the API. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Architecture

SOLID ports/adapters:

- Domain packages (`anga`, `muhurta`, `panchang`, …) depend on `ephemeris` interfaces only.
- Swiss Ephemeris CGO lives solely in `internal/ephemeris/swe`.
- Tests use `internal/ephemeris/fake` without CGO.
- OAuth M2M validation lives in `internal/auth` (injected into HTTP middleware; domain stays auth-free).
- Process knobs load from env via `internal/config`.

**Diagrams & decisions:** [docs/architecture/](docs/architecture/) — PlantUML C4 (C1–C3), sequence diagrams, and [DESIGN.md](docs/architecture/DESIGN.md).
## Configuration

```bash
cp .env.example .env   # local only; gitignored
# Edit .env, then:
go run ./cmd/api       # loads .env if present; real env vars win
```

**Production:** set env vars in the platform (do not rely on `.env`). Keep this API private; terminate TLS at the edge. A future BFF should obtain an OAuth2 **client_credentials** token and call `/v1` with `Authorization: Bearer <token>`.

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
| `API_MAX_RANGE_DAYS` | `366` | Max span for `/v1/events` and `/v1/eclipses` |
| `CACHE_TTL_SECONDS` | `60` | `0` disables |
| `CACHE_MAX_ENTRIES` | `2048` | In-memory GET cache size |
| `FESTIVAL_RULES` / `FESTIVAL_RULES_DIR` | `data/festivals` | Festival catalog |
| `NOMINATIM_USER_AGENT` | Panchang/1.0… | OSM policy |
| `NOMINATIM_TIMEOUT_SECONDS` | `15` | Outbound timeout |
| `OTEL_ENABLED` | `false` | Enable OTLP traces + metrics |
| `OTEL_SERVICE_NAME` | `panchang-api` | Resource service.name |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | — | `host:4318` or `http://host:4318` |
| `OTEL_EXPORTER_OTLP_INSECURE` | `true` | Skip TLS to collector (local) |

### OAuth M2M contract (for external BFF)

1. Use OAuth2 **client_credentials** against your IdP.
2. Request audience = `API_AUDIENCE`.
3. Use a confidential client listed in `API_ALLOWED_CLIENTS`.
4. Send `Authorization: Bearer <access_token>` on every `/v1/*` call.
5. Do **not** forward end-user login tokens to this API.

Probes (unauthenticated): `GET /live` (or `/health`), `GET /ready`.

## Build

```bash
# Unit tests (no Swiss Ephemeris required) — same as CI `test` job
go test ./...

# Swiss Ephemeris tests/build — same as CI `swiss` job (host CGO)
./scripts/setup-swisseph.sh
make swiss-test

# Local API (preferred): Podman compose — Swiss image, REQUIRE_SWISS=true
cp .env.example .env          # AUTH_DISABLED=true for smoke without IdP
make smoke                    # compose-up + /live /ready /v1 checks
# or: make compose-up && curl ...
make compose-down

# Bare host run (fake ephemeris; not the prod path)
go run ./cmd/api

# Host Swiss run (optional; prefer Podman smoke above)
export AUTH_DISABLED=true
export REQUIRE_SWISS=true
export SE_EPHE_PATH=./third_party/swisseph/ephe
make run-swiss
```

CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)): parallel `test` (unit tests, **govulncheck**, blocking golangci-lint), `swiss` (SE CGO tests/build), and `image` (Dockerfile build, no push).

Local dependency scan: `make govulncheck`.

## Docker / Podman

Multi-stage image builds Swiss Ephemeris (`-tags swiss`), copies `data/` + ephe files, runs as non-root with `REQUIRE_SWISS=true`.
**Preferred local stack:** Podman (`make compose-up` / `make smoke`).

```bash
cp .env.example .env          # AUTH_DISABLED=true for local smoke
make compose-up               # uses podman compose when podman is installed
# or: podman compose up --build -d
```

Compose wires `REQUIRE_SWISS=true`, `OTEL_ENABLED=true`, and `OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4318` (overrides `.env`).
Collector config: [`deploy/otel-collector.yaml`](deploy/otel-collector.yaml) (OTLP + Prometheus `:8889`).
Production OTLP forward example: [`deploy/otel-collector-prod.yaml`](deploy/otel-collector-prod.yaml).
Kubernetes: [`deploy/k8s/`](deploy/k8s/).

## API

- `GET /live` / `GET /health` — liveness
- `GET /ready` — readiness (auth + festival rules; Swiss when `REQUIRE_SWISS`)
- `GET /v1/license` — AGPL / source notice (requires M2M when auth enabled)
- `GET /v1/panchang/daily?lat=&lon=&tz=&date=` — daily panchang
- `GET /v1/festivals?lat=&lon=&tz=&date=` — festivals for a day (sunrise angas)
- `GET /v1/festivals/month?lat=&lon=&tz=&year=&month=` — month calendar with festivals
- `GET /v1/muhurta/daily?lat=&lon=&tz=&date=` — core muhurtas + Choghadiya + Hora
- `GET /v1/events?from=&to=` — planetary sign ingress / stations / sankranti
- `GET /v1/sankranti?from=` — next nirayana Sun sankranti (precise ingress; Maghe/Saune/Baisakh names)
- Daily panchang includes `solar_month` (saura month + opening sankranti + `is_sankranti_day`) and `next_sankranti`
- `GET /v1/calendar/ad-to-bs?date=` / `GET /v1/calendar/bs-to-ad?bs=` — Nepali solar Bikram Sambat via civil tables (see `data/bs/`); astronomy generate + adjustments kept for study
- `GET /v1/calendar/bs/year?year=` — BS year overview (12 months, AD start/end) for UI
- `GET /v1/calendar/bs/month?year=&month=` — BS month grid (each day → AD + weekday) for UI
- `GET /v1/calendar/bs-adjustments` — civil−astro month-delta summary (`?detail=1` for full book)
- `GET /v1/eclipses?from=&to=` — approximate solar/lunar eclipses (geometry; SE eclipse API later)
- `POST /v1/kundali` — janma kundali (Whole Sign), dignity, graha yuddha; optional vargas + Vimshottari
- `POST /v1/dasha/vimshottari` — current mahadasha / antardasha / pratyantardasha
- `GET /v1/places/search?q=&limit=` — Nominatim geocode + IANA timezone (use returned `lat`/`lon`/`timezone` on other endpoints)
- `GET /v1/places/timezone?lat=&lon=` — offline IANA timezone for coordinates
- `POST /v1/shadbala` — six-fold strength (first-pass approximation; same birth body as kundali)
- `POST /v1/ashtakavarga` — Bhinnashtakavarga + Sarvashtakavarga bindus
- `POST /v1/match` — Ashta Koota 36-guna match (`{"boy":{...},"girl":{...}}` birth bodies)

Default ayanamsa: Lahiri. Calculations always take **lat / lon / tz** directly; places search is UX only.

### Kundali body example

```json
{
  "lat": 28.61,
  "lon": 77.21,
  "tz": "Asia/Kolkata",
  "birth_time": "1990-05-15T10:30:00Z",
  "ayanamsa": "lahiri",
  "include_vargas": true,
  "include_dasha": true,
  "at": "2026-08-05T12:00:00Z"
}
```

