# Swiss Ephemeris (third_party)

Production planetary positions require the free/AGPL Swiss Ephemeris C library.

## One-shot setup

```bash
./scripts/setup-swisseph.sh
```

This clones https://github.com/aloistr/swisseph at the pinned revision in `scripts/setup-swisseph.sh`
into this directory (gitignored except this README), builds `libswe.a` with `-DTLSOFF`,
and requires the bundled `ephe/` data files.

## Run / test with CGO

```bash
export CGO_ENABLED=1
export SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./...
go run -tags swiss ./cmd/api
```

Without `-tags swiss` (or when `SE_EPHE_PATH` is unset), the API uses the fake ephemeris for development.
