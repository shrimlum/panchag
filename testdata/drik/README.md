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
| Nishita + core muhurtas | `muhurtas` (Brahma, Vijaya, Godhuli, Sandhya, Rahu, Yamaganda, Gulika, Dur, …) |
| Day yogas / flags | `yogas` (Sarvartha, Ravi, Amrit, timed Ganda Mool), `day_flags` |
| Choghadiya / Hora sample | via `muhurta.Service` when fixture sets choghadiya/hora expects |
| Udaya Lagna / Panchaka Rahita | muhurta daily tables (rahita = weekday rule table) |
| Festival Gregorian day | `festival.Service` (Udaya / puurvaviddha) |

**Intentional omissions (not Phase B failures):** full Smarta–Vaishnava multi-kaala trees (beyond parallel Ekadashi IDs); Anandadi yogas; BPS shadbala; ethnic calendars; Nepal Sambat jatras.

**Rule-verified (not always on Drik UI):** Tarabalam/Chandrabalam tables; electional purpose scoring (`/v1/muhurta/for`).

## Format

JSON files in this directory (`*.json`):

| Field | Meaning |
|-------|---------|
| `location` | lat/lon/tz used for the API request |
| `date` | civil `YYYY-MM-DD` |
| `expect.sunrise_local` / `sunset_local` | `HH:MM:SS` in location timezone |
| `expect.*_start_local` / `*_end_local` | muhurta / yoga / choghadiya clocks |
| `expect.panchaka_rahita_count` | expected rahita window count |
| `expect.udaya_lagna_min_count` | minimum rising-sign spans |
| `expect.festivals` | catalog ids that must match that civil day |
| `tolerances.*_seconds` | allowed absolute error |

## Running

```bash
go test ./internal/panchang -run TestDrikFixturesLoad

export CGO_ENABLED=1 SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./internal/panchang -run TestDrikGoldenSwiss
```

Update fixture `expect` fields after comparing a live SE run to Drik for the same city/date.
