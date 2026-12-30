# Caching

Layers used by the API for performance. Deterministic astronomy results are safe to cache; invalidate when rule catalogs or key schemas change.

## Layers and TTLs

| Layer | Where | Default TTL | Scope |
|-------|--------|-------------|--------|
| HTTP GET response | In-process (`CACHE_TTL_SECONDS`) | ~60s | **Not used for Connect RPCs** (POST). Kept for probes only if ever applicable; prefer Redis + BFF cache |
| Compute (panchang/muhurta daily) | Redis (`COMPUTE_CACHE_TTL_SECONDS`, default 86400) | ~24h | Shared across pods; keys `panchang:daily:v3:…` / `muhurta:daily:v2:…` (civil `YYYY-MM-DD` from request, or **location timezone “today”** when date omitted) |
| Nominatim search | In-process on the geocoder | 1h | Per process; max 512 entries |
| Electional chaturmas / eclipse sutak | In-process maps on `electional.Service` | Process lifetime | Cleared on API restart |

Coords in Redis and electional map keys use six-decimal rounding (`domain.FormatCoord6`).

## When festival or electional rules change

1. Bump the Redis key prefix version (`panchang:daily:vN` / `muhurta:daily:vN`) **or** flush Redis.
2. Restart API pods to clear electional in-memory maps and the HTTP TTL cache.
3. Re-run cache warm (below) so diaspora festival traffic stays fast.

## New compute keys checklist

Never omit from a new Redis/compute key:

- `ayanamsa`
- birth nakshatra / rashi when the result depends on them
- purpose id for electional/muhurta purpose-specific blobs
- timezone and rounded lat/lon

## First deploy: warm diaspora festival hubs

Do **not** block `/ready` on warming. After the API is Ready:

```bash
make smoke          # fast health checks
make cache-warm     # festivals for all cities in data/cache-warm-cities.tsv, then verify Redis
```

`make cache-warm` waits for `/ready`, then for each row in [`data/cache-warm-cities.tsv`](../data/cache-warm-cities.tsv) (Nepal majors + Nepali diaspora hubs) calls `PanchangService/GetFestivalsMonth` (Connect JSON) for all 12 months of the **current and next** Gregorian year (~730 daily Redis keys per city). Default verify threshold is **`cities × 700`** keys matching `panchang:daily:v3:*` (override with `CACHE_WARM_MIN_KEYS`).

Expect the first full run to take a long time (Swiss process mutex × ~47 cities × ~730 days).

- Local compose: `AUTH_DISABLED` as in smoke; Redis verify uses `compose exec redis-master` when the host port is unpublished.
- Production: set `TOKEN` (Bearer) for M2M; apply ConfigMap + Job after the Deployment is Ready:

```bash
kubectl apply -f deploy/k8s/cache-warm-cities-configmap.yaml
kubectl apply -f deploy/k8s/cache-warm-job.yaml
kubectl wait --for=condition=complete job/panchang-cache-warm --timeout=8h
```

Keep the ConfigMap in sync when editing `data/cache-warm-cities.tsv`. Job must exit 0 before calling first deploy complete.

Re-run after Redis flush, festival rule imports, or when compute TTL ages out.
