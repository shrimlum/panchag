# Swiss Ephemeris (third_party)

Production planetary positions require the free/AGPL Swiss Ephemeris C library.

## One-shot setup

```bash
./scripts/setup-swisseph.sh
```

This clones https://github.com/aloistr/swisseph into `third_party/swisseph/` (fully gitignored; see `third_party/swisseph.README.md`),
builds `libswe.a`, and uses the bundled `ephe/` data (or downloads a minimal set).

## Run / test with CGO

```bash
export CGO_ENABLED=1
export SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./...
go run -tags swiss ./cmd/api
```

Without `-tags swiss` (or when `SE_EPHE_PATH` is unset), the API uses the fake ephemeris for development.
