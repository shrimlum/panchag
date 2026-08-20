# Drik golden fixtures

Pinned snapshots for regression against high-visibility
[Drik Panchang](https://www.drikpanchang.com/) city/date pages under `-tags swiss`.

## Phase B day-page checklist

For each fixture city/date we assert (when `expect` fields are set):

| Field | API / engine |
|-------|----------------|
| Sunrise / sunset | `DailyResult.sunrise` / `sunset` |
| Moonrise / moonset | optional |
| Tithi, nakshatra, yoga, karana, vara | Udaya (sunrise) angas |
| Tithi / nak / yoga **ends at** | `*.ends_at` via `anga.AttachEnds` |
| Chandramasa | `lunar_month` amanta + `purnimanta_*` labels |
| Adhika | `lunar_month.adhika` |
| Saura month / sankranti day | `solar_month` |
| Nishita + core muhurtas | `muhurtas` (Brahma, Vijaya, Godhuli, Sandhya, Dur Muhurtam, …) |
| Day yogas / flags | `yogas` (Sarvartha Siddhi, Ravi Yoga, Amrit Kalam), `day_flags` (Panchak, Ganda Mool, Vinchudo) |
| Festival Gregorian day | `festival.Service` (Udaya / puurvaviddha) |

**Intentional omissions (not Phase B failures):** full Smarta–Vaishnava multi-kaala trees; Udaya Lagna / Panchaka Rahita tables; BPS shadbala; ethnic calendars. Hora is on `/v1/muhurta/daily` only.

## Format

JSON files in this directory (`*.json`):

| Field | Meaning |
|-------|---------|
| `location` | lat/lon/tz used for the API request |
| `date` | civil `YYYY-MM-DD` |
| `expect.sunrise_local` / `sunset_local` | `HH:MM:SS` in location timezone |
| `expect.tithi_number` | 1–30 at sunrise (udaya) |
| `expect.*_ends_local` | anga end clock (optional) |
| `expect.nakshatra_number` / `yoga_number` / `karana_name` | Udaya angas |
| `expect.lunar_month_number` / `purnimanta_number` / `adhika` | Chandramasa |
| `expect.solar_month_number` / `is_sankranti_day` | saura month |
| `expect.festivals` | catalog ids that must match that civil day |
| `tolerances.*_seconds` | allowed absolute error |

## Running

```bash
go test ./internal/panchang -run TestDrikFixturesLoad

export CGO_ENABLED=1 SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./internal/panchang -run TestDrikGoldenSwiss
```

Update fixture `expect` fields after comparing a live SE run to Drik for the same city/date.
