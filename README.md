# Panchang

HTTP API for Hindu **panchang**, festivals, muhurta, kundali, and related Jyotish calculations — plus Nepali Bikram Sambat calendar helpers.

Designed as a **private backend API** (call it from your own BFF or service with OAuth2 machine-to-machine tokens). **Connect / Protobuf** contract under `panchang.v1` (JSON codec supported for curl/scripts).

## What the API covers

| Area | Examples |
|------|----------|
| Daily panchang | Tithi, nakshatra, yoga, karana, sunrise/sunset, solar month |
| Festivals & muhurta | Day/month festivals, Choghadiya, Hora |
| Charting | Kundali, dasha, shadbala, ashtakavarga, guna match |
| Rashifal | Moon-sign gochara (daily / weekly / monthly / yearly) |
| Seasons | Tropical equinoxes and solstices |
| Calendar & sky | AD↔BS, sankranti, planetary events, eclipses |
| Places | Geocode + timezone helpers for lat/lon/tz inputs |

Unauthenticated probes: `GET /live`, `GET /ready`. Full RPC list: [docs/api.md](docs/api.md). BFF codegen: [docs/bff-client.md](docs/bff-client.md).

## Swiss Ephemeris

Production-accurate planetary positions depend on **[Swiss Ephemeris](https://www.astro.com/swisseph/)** (free / AGPL edition). The Docker/Podman image builds with Swiss enabled (`REQUIRE_SWISS=true`). Host unit tests can run against a fake ephemeris without CGO.

Setup details: [third_party/swisseph.README.md](third_party/swisseph.README.md) and [docs/development.md](docs/development.md).

## License

**AGPL-3.0** for this project **and** for the Swiss Ephemeris free edition it uses.

If you run this API as a network service, you must offer corresponding source to users. See [LICENSE](LICENSE) and [NOTICE](NOTICE). `MetaService/GetLicense` returns a short network notice.

## Build & test status

[![CI](https://github.com/shrimlum/panchag/actions/workflows/ci.yml/badge.svg?branch=first-pass)](https://github.com/shrimlum/panchag/actions/workflows/ci.yml)

CI runs unit tests, `govulncheck`, golangci-lint, Swiss Ephemeris CGO tests, and a Docker image build. See [.github/workflows/ci.yml](.github/workflows/ci.yml).

```bash
go test ./...          # unit tests (fake ephemeris)
make swiss-test        # after ./scripts/setup-swisseph.sh
make govulncheck
```

## Run locally

Preferred path uses **Podman** (or Docker Compose) so the Swiss image and `REQUIRE_SWISS=true` are enforced:

```bash
cp .env.example .env   # AUTH_DISABLED=true for smoke without an IdP
make smoke             # compose-up + health + sample Connect RPC
# API: http://localhost:8080
make compose-down
```

More options (host `go run`, env vars, auth, Kubernetes): [docs/development.md](docs/development.md).

## Documentation

| Doc | Contents |
|-----|----------|
| [docs/api.md](docs/api.md) | API overview and endpoints |
| [docs/development.md](docs/development.md) | Config, auth, build, Docker/K8s |
| [docs/architecture/](docs/architecture/) | Design decisions and C4 / sequence diagrams |
| [docs/architecture/DESIGN.md](docs/architecture/DESIGN.md) | Recorded architecture decisions |
