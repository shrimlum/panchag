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

`festival_pins_2017_2028.json` (filename kept; also mirrored in
`festival_pins_2017_2030.json`) — Drik-agreed Gregorian days for Kathmandu
(geoname 1283240) and Chicago (4887398). Consumed by
`TestDrikFestivalPins2017_2030Swiss` in `internal/festival`.

```bash
export CGO_ENABLED=1 SE_EPHE_PATH=$PWD/third_party/swisseph/ephe
go test -tags swiss ./internal/festival -run 'TestDrikFestival'
```

### 2027–2028 parity

Core non-Holi pins for **KTM + CHI 2027 and 2028** are intended to match Drik
(including both Janmashtami school IDs). **Holi is excluded** from that 100%
claim for Nepal (see below).

**Krishna Janmashtami (parallel):** `krishna-janmashtami` = Smarta (Nishita
Ashtami–Rohini / Jayanti; when Jayanti yoga exists but never meets Nishita and
Ashtami starts after a Saptami sunrise with Rohini the next Nishita only, Smarta
joins the Udaya Ashtami day — Drik “single date”, e.g. KTM/CHI **2027-08-25**
and CHI **2024-08-26**; when Rohini begins only after Ashtami ends — Drik
“without Rohini” — keep the bare Ashtami Nishita night, e.g. CHI 2017/2022/2025);
`krishna-janmashtami-vaishnava` = Vaishnava/ISKCON (Udaya Ashtami, never
Saptami). Both IDs are pinned for 2026–2028 KTM/CHI.

**Holi exception (Nepal dual schools):** Drik’s KTM pages follow the
Delhi/India Holi school (Holika Dahan + Rangwali/color +1). This engine keeps
Nepal’s **parallel** listing: `holi-holika` (`holika_drik` Bhadra-over /
Punchha) + `holi-hills` (same civil day, `nepal_only`) + `holi-color` (+1
Terai). Do not collapse KTM to Drik’s single-school Holi set. Outside Nepal,
`holi-hills` is filtered out.

Open mismatches still omitted until criteria settle: some Diwali/Shivaratri
ahead years; KTM Holika 2026 (Drik 2026-03-03 vs Punchha 2026-03-02); Ganesh
when Chaturthi starts after midday; Vijaya Aparahna vs Udaya listing; KTM
2027 Akshaya Tritiya / Radhashtami (engine Madhyahna day may be −1 vs Drik
listing — not pinned). Makara uses sunset→next-sunrise observation (Drik
Observation Date). **Akshaya Tritiya** and **Radha Ashtami** use **Madhyahna**
(+Aparahna/Udaya fallbacks as catalogued). Solar sankranti festivals ignore
lunar adhika/`nija_only`.

## Ekadashi yearly goldens (2016–2028)

`ekadashi_dates_2016_2028.json` — scraped Drik Smarta
(`/vrats/ekadashidates.html`) and ISKCON (`/iskcon/iskcon-ekadashi-list.html`)
for Kathmandu (1283240) and Chicago (4887398). Consumed by
`TestDrikEkadashiGoldens2016_2028` in `internal/festival`. `smarta_primary`
is the family fast day (first Udaya; kshaya; alpa-Gauna when leftover at the next sunrise dies within 2 muhurtas).


