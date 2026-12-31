# Nepali Bikram Sambat (solar)

Separate from core panchang. Conversion uses **civil** (NPNS-aligned) month lengths.
Astronomy generation stays for study; **adjustments** = civil − astro month deltas so we can learn the collective border-day pattern and later self-tune.

## Pipeline

1. **Generate** (optional / audit) — sankranti month lengths → `generated/calendar-data.json` (`cmd/bs-generate`, Swiss Ephemeris)
2. **Verify** — compare generated vs civil (`cmd/bs-verify`)
3. **Adjustments** — write civil−astro deltas → `adjustments.json` (`cmd/bs-adjustments`)
4. **Convert** — AD↔BS from **civil** tables (`/v1/calendar/ad-to-bs`, `bs-to-ad`)
5. **UI grids** — `GET /v1/calendar/bs/year?year=` and `GET /v1/calendar/bs/month?year=&month=` (Baisakh=1 … Chaitra=12)

## Files

| Path | Role |
|------|------|
| `reference/calendar-data.json` | Civil conversion source of truth. BS 2000–2083 NPNS/Gazette; BS 2084–2100 analog forecast |
| `generated/calendar-data.json` | Sankranti-generated astronomy calendar (kept; not used for API conversion) |
| `adjustments.json` | Learned month deltas (`civil − astro`) for pattern study |

## Regenerate study artifacts

```bash
export CGO_ENABLED=1 SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go run -tags swiss ./cmd/bs-generate -from 2000 -to 2100
go run ./cmd/bs-verify -min-pct 70
go run ./cmd/bs-adjustments
```

Schemes: conversion `nepali_civil_table`; generated `nepali_solar_generated`.
Default location Kathmandu, ayanamsa Lahiri.

API: `GET /v1/calendar/bs-adjustments` (summary) or `?detail=1` (full year/month deltas).

## Forecast (future years)

`ForecastCalendar(astro, civil, book)` pins civil years and fills missing years by
copying the most recent official year with the same sankranti month-length pattern
(`AnalogMonthLengths`). BS 2084–2100 in `reference/` are that forecast until NPNS
publishes those years. When official tables land, merge them, bump the pinned
range, and re-project later years.
