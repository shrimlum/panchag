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
| Nishita + core muhurtas | `muhurtas` (Brahma, Vijaya, Godhuli, Rahu, Yamaganda, Gulika, Dur, …). **Sandhya** uses Smṛti ghaṭī (not Drik UI clocks). |
| Day yogas / flags | `yogas` (Sarvartha, Ravi, Amrit, timed Ganda Mool), `day_flags` |
| Choghadiya / Hora sample | via `muhurta.Service` when fixture sets choghadiya/hora expects |
| Udaya Lagna / Panchaka Rahita | muhurta daily tables (rahita = weekday rule table) |
| Festival Gregorian day | `festival.Service` (Udaya / puurvaviddha) |

**Intentional omissions (not Phase B failures):** Anandadi yogas; BPS shadbala; ethnic calendars; Nepal Sambat jatras. Smarta/Vaishnava **Janmashtami** and **Ekadashi** parallel IDs are implemented. Yearly Drik Ekadashi lists (Smarta + ISKCON, Kathmandu + Chicago, 2016–2028) live in `ekadashi_dates_2016_2028.json` (not a day-page fixture).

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

## Festival civil-day pins (2017–2030)

`festival_pins_2017_2028.json` (filename kept; coverage through **2030**) — Drik-agreed
Gregorian days for Kathmandu (geoname 1283240) and Chicago (4887398). Consumed by
`TestDrikFestivalPins2017_2030Swiss` in `internal/festival`.

```bash
export CGO_ENABLED=1 SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./internal/festival -run 'TestDrikFestival'
```

Open mismatches (some Diwali/Shivaratri ahead years; KTM Holika 2026
Drik lists 2026-03-03 after Purnima ends while Pradosh-with-Bhadra yields 2026-03-02;
Ganesh when Chaturthi starts after midday; Vijaya Aparahna vs Udaya listing) are
omitted from the pin file until criteria settle. Makara uses sunset→next-sunrise
observation (Drik Observation Date). **Akshaya Tritiya** and **Radha Ashtami** use
**Madhyahna** (+Aparahna/Udaya fallbacks as catalogued). Solar sankranti festivals
ignore lunar adhika/`nija_only`. **Krishna Janmashtami:** `krishna-janmashtami` =
Smarta (Nishita Ashtami–Rohini / Jayanti); `krishna-janmashtami-vaishnava` =
Vaishnava/ISKCON (Udaya Ashtami, never Saptami). **Holika** uses `holika_drik`
(Bhadra-over / Punchha; never Mukha).

## Ekadashi yearly goldens (2016–2028)

`ekadashi_dates_2016_2028.json` — scraped Drik Smarta
(`/vrats/ekadashidates.html`) and ISKCON (`/iskcon/iskcon-ekadashi-list.html`)
for Kathmandu (1283240) and Chicago (4887398). Consumed by
`TestDrikEkadashiGoldens2016_2028` in `internal/festival`. `smarta_primary`
is the family fast day (first Udaya; kshaya; alpa-Gauna when leftover at the next sunrise dies within 2 muhurtas).


