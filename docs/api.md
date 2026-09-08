# API overview

Panchang exposes a JSON HTTP API under **`/v1`**. Keep it on a private network; terminate TLS at the edge. Callers should use OAuth2 **client_credentials** (M2M) when auth is enabled — see [development.md](development.md#oauth-m2m).

Default ayanamsa: **Lahiri**. Calculations take **`lat` / `lon` / `tz`** directly; place search is only a helper to obtain those.

## Probes (no auth)

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/live` or `/health` | Liveness |
| `GET` | `/ready` | Readiness (auth config, festival rules; Swiss when required) |

## `/v1` routes

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/v1/license` | AGPL / source notice |
| `GET` | `/v1/panchang/daily` | Daily panchang (`lat`, `lon`, `tz`, `date`) |
| `GET` | `/v1/festivals` | Festivals for a day |
| `GET` | `/v1/festivals/month` | Month calendar with festivals |
| `GET` | `/v1/muhurta/daily` | Core muhurtas, Choghadiya (+ vela flags), Hora, day yogas / flags, Udaya Lagna, Panchaka Rahita |
| `GET` | `/v1/muhurta/for` | Ranked auspicious windows for a purpose (`purpose=buy_home\|…`) |
| `GET` | `/v1/muhurta/month` | Best eligible days in a Gregorian month for year-calendar purposes |
| `GET` | `/v1/muhurta/purposes` | List supported electional purposes and required params |
| `GET` | `/v1/events` | Planetary ingress / stations / sankranti (`from`, `to`) |
| `GET` | `/v1/sankranti` | Next nirayana Sun sankranti |
| `GET` | `/v1/calendar/ad-to-bs` | Gregorian → Bikram Sambat |
| `GET` | `/v1/calendar/bs-to-ad` | Bikram Sambat → Gregorian |
| `GET` | `/v1/calendar/bs/year` | BS year overview |
| `GET` | `/v1/calendar/bs/month` | BS month grid |
| `GET` | `/v1/calendar/bs-adjustments` | Civil−astro adjustment summary |
| `GET` | `/v1/eclipses` | Solar/lunar eclipses (SE preferred) + Sutak / viewing |
| `GET` | `/v1/places/search` | Geocode + timezone (`q`) |
| `GET` | `/v1/places/timezone` | Offline IANA timezone (`lat`, `lon`) |
| `POST` | `/v1/kundali` | Birth chart (Whole Sign), dignity, optional vargas/dasha |
| `POST` | `/v1/dasha/vimshottari` | Current dasha levels |
| `POST` | `/v1/shadbala` | Six-fold strength (first-pass) |
| `POST` | `/v1/ashtakavarga` | Bhinnashtakavarga + Sarvashtakavarga |
| `POST` | `/v1/match` | Ashta Koota 36-guna match |
| `GET` | `/v1/rashifal/daily` | Moon-sign gochara for a civil day (all 12 rashis) |
| `GET` | `/v1/rashifal/weekly` | Gregorian Mon–Sun week aggregation |
| `GET` | `/v1/rashifal/monthly` | Gregorian month aggregation |
| `GET` | `/v1/rashifal/yearly` | Gregorian year aggregation |
| `GET` | `/v1/seasons` | Tropical equinoxes & solstices for a Gregorian year |

Daily panchang responses include `solar_month`, `next_sankranti`, `muhurtas`, `yogas`, and `day_flags` when available.

### Festivals (`GET /v1/festivals`, `/v1/festivals/month`)

Ekadashi may appear as **two** matches when both schools apply: Smarta/Udaya (`ekadashi-shukla`, …) and Vaishnava Arunodaya twins (`ekadashi-shukla-vaishnava`, …). They are parallel catalog IDs — not alternatives gated by a `school` query. Clients should display both when present (same civil day or adjacent when Vaishnava is postponed for Dashami-vedha).

### Muhurta daily (`GET /v1/muhurta/daily`)

Query: `lat`, `lon`, `tz`, `date` (optional `ayanamsa`).

| Field | Contents |
|-------|----------|
| `sunrise` / `sunset` | Exact UTC instants |
| `sunrise_local` / `sunset_local` | Nearest-minute local clocks (Drik-style; do not truncate raw times) |
| `core` | Rahu/Yamaganda/Gulika, Brahma (14th night muhurta), Pratah/Sayahna Sandhya, Abhijit, Vijaya, Dur Muhurtam, Godhuli, Nishita — each with `start_time`/`end_time` plus rounded `start_local`/`end_local` |
| `choghadiya` | 8 day + 8 night slots; optional `vaar_vela`, `kaal_vela`, `kaal_ratri`; includes `*_local` |
| `hora` | 24 planetary hours from sunrise; includes `*_local` |
| `yogas` | Timed windows: Sarvartha Siddhi, Ravi Yoga, Amrit Kalam, timed Ganda Mool; includes `*_local` |
| `day_flags` | Panchak, Ganda Mool, Vinchudo (`active` bool) |
| `udaya_lagna` | Rising-sign spans sunrise→next sunrise |
| `panchaka_rahita` | Weekday rahita daytime slots (8-part table) |
| `tarabalam` / `chandrabalam` | Optional when `birth_nakshatra` / `birth_rashi` query params set |
| `highlights` | Curated `auspicious`, `avoid`, raw `choghadiya_good`, and ranked `good_windows` (Amrit/Shubh/Labh minus Rahu/Yamaganda/Gulika/Dur/velas) |

For generic intraday timing (travel, business, exams, etc.) use **`/v1/muhurta/daily`** — there is no separate purpose ID. Event-specific shastra uses **`/v1/muhurta/for?purpose=…`** (14 purposes; see catalog below).

### Muhurta for purpose (`GET /v1/muhurta/for`)

Nepali Choghadiya-centric electional scoring for activities.

Query: `lat`, `lon`, `tz`, `date`, **`purpose`** (required), optional `birth_nakshatra` (1–27), `birth_rashi` (1–12), **`birth_date`** (`YYYY-MM-DD`, required for `namkaran`), optional **`limit`** (1–20, default 10 windows), `ayanamsa`.

Discover purpose IDs via `GET /v1/muhurta/purposes` (19 purposes in [`data/electional/purposes.tsv`](../data/electional/purposes.tsv)). Purposes include `category` (`major`) and `ui_mode` (`year_calendar`, `sanskara_day`, `daily`, `vrat`). Notable gated purposes:

- **`marriage` (tier A)** — strictest: lunar month/tithi, adhika, panchak, Chaturmas, Guru/Shukra combust, **Pitru Paksha**, **eclipse Sutak**, weekday forbid, sunrise/window nakshatra, Vishti karana, 48 min window
- **`griha_pravesh` (tier B)** — Chaturmas, combust, Pitru Paksha, eclipse Sutak, adhika, panchak, tithi forbid, window lagna/Vishti/combust gates, 48 min
- **`buy_home` / `buy_vehicle` (tier C)** — Pitru Paksha, eclipse Sutak, Amavasya/Chaturdashi tithis; Vishti at window start; `buy_home` also rejects panchak days
- **`engagement` (tier D)** — marriage-family month/tithi/adhika gates + Pitru/eclipse + window lagna/Vishti
- **`annaprashan` / `namkaran` / `mundan` (tier D sanskara)** — allow-lists and/or life-day anchor; Pitru/eclipse; window Vishti/yoga
- **`shiva_pooja`, `hom_havan`, `satya_narayan_pooja`, … (tier E ritual)** — Pitru/eclipse/Amavasya forbid + 48 min; calendar **boosts** on favorable weekday/tithi (`boost_*` columns)
- **`application_submit`, `business_*`, `new_job`, `contract_signing` (tier F)** — Pitru/eclipse/Amavasya day forbid; favorable weekday/tithi/nakshatra **boost scores** without rejecting other days
- **`buy_vehicle`** — slots starting at or after **21:00** local are dropped
- **`namkaran`** — requires `birth_date`; only life days **11 or 12** (birth day = day 1 in `tz`)

Other removed IDs (`travel`, `exam`, `medical`, …) still use **`/v1/muhurta/daily`** only.

Response fields:

| Field | Meaning |
|-------|---------|
| `eligible` | Whether calendar gates passed for this civil date |
| `gate_reasons` | Why the day was rejected (e.g. `pitru_paksha forbidden`, `eclipse_sutak forbidden`, `chaturmas forbidden`) |
| `category` / `ui_mode` | Purpose grouping for client routing |
| `tags` | Purpose metadata (e.g. `cultural_optional`) |
| `life_day` | Computed life day when `birth_date` is provided |
| `expected_dates` | Suggested civil dates for allowed life days (Namkaran helper) |
| `best_times` | Top 1–3 curated windows (subset of `windows`) |
| `windows` | Full ranked intervals with `score`, `matched_rules`, choghadiya/hora/lagna context |
| `notes` | e.g. no window meets minimum duration |

Scoring prefers Amrit/Shubh/Labh, subtracts Rahu/Yamaganda/Gulika/Dur and velas, boosts Abhijit/Vijaya/Amrit Kalam/etc., optional Tara filter. Windows shorter than the purpose `min_window_minutes` are dropped (5 min default for year-calendar pages; 48 min for major rituals).

### Muhurta month (`GET /v1/muhurta/month`)

Rank best **days** in a Gregorian month for **`ui_mode=year_calendar`** purposes (`marriage`, `griha_pravesh`, `buy_home`, `buy_vehicle`).

Query: `lat`, `lon`, `tz`, **`year`**, **`month`** (1–12), **`purpose`** (required), optional `birth_nakshatra`, `birth_rashi`, `birth_date`, **`limit`** (1–31, default 7 ranked days), `ayanamsa`.

Returns `{ year, month, purpose, scanned_days, eligible_days, days: [{ date, tithi, nakshatra, best_score, best_time, window_count }] }`.

Use `/v1/muhurta/for?date=…` after picking a day. Sanskara/daily/vrat purposes return **400** on this route.

### Eclipses (`GET /v1/eclipses`)

Query: `from`, `to` (required), optional `ayanamsa`, optional `lat` / `lon` / `tz`, optional `visible_only=true`.

Prefers Swiss `when_*` (`source: "se"`); geometry fallback when the adapter is not an `EclipseFinder`.

| Field | Contents |
|-------|----------|
| `kind` / `type` / `peak_time` | Solar or lunar; classification; UTC peak |
| `source` | `se` or `geometry` |
| `local` | When place set: visibility, magnitude, alts, `contacts` (first…fourth, optional lunar penumbral first/fourth + local clocks) |
| `sutak` | `traditional`: solar **12h** / lunar **9h** before first (umbral) contact; `relaxed` kids/old/sick **3h**; ends at last contact. `applies` follows local visibility when place set. Omitted without contacts |
| `moon_sign` | Sidereal Moon rashi at peak (`number` 1–12, `name`) |
| `moon_nakshatra` | Moon nakshatra at peak (`number`, `name`, `pada`, `lord`) |
| `sun_sign` | Sidereal Sun rashi at peak |
| `rashi_impacts` | All 12 birth moon-sign impacts (`beneficial_moon_signs`, `challenging_moon_signs`, `highly_activated_moon_signs`, `signs[]`) |
| `viewing` | Ritual darshan: solar never `allowed`; lunar notes for visibility — use `local.visible` for geographic visibility |

### Muhurta purposes (`GET /v1/muhurta/purposes`)

Returns `{ "purposes": [{ "id", "name_en", "category", "ui_mode", "drik_ref", "tags", "required_params", "description" }, …] }` for client discovery.

Minute clocks use **round-to-nearest** (≥30s up), not truncation — so `19:42:58` displays as `7:43 PM`.

`/v1/panchang/daily` mirrors core muhurta/yoga fields as `muhurtas`, `yogas`, and `day_flags`.

### Kundali / birth body example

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

Match uses `{"boy":{...},"girl":{...}}` with the same birth fields.

### Rashifal (`GET /v1/rashifal/daily|weekly|monthly|yearly`)

Structured **Moon-sign** (janma Chandra) gochara for all 12 rashis — scheme `moon_sign_gochara_v2`. Includes sector highlights, bilingual summaries, and score explanations (no long narrative prose).

| Route | Query | Window |
|-------|--------|--------|
| `/daily` | `lat`, `lon`, `tz`, `date`, optional `rashi` (1–12), `ayanamsa` | Local sunrise on `date` |
| `/weekly` | same as daily | Gregorian Mon–Sun week containing `date` (in `tz`) |
| `/monthly` | `lat`, `lon`, `tz`, `year`, `month` (1–12), optional `rashi`, `ayanamsa` | Calendar month; samples every 3rd day |
| `/yearly` | `lat`, `lon`, `tz`, `year`, optional `rashi`, `ayanamsa` | Jan–Dec; samples 1st of each month |

**Location:** Gochara house offsets for a given janma rashi at one UTC instant are the same worldwide. `lat`/`lon`/`tz` select local sunrise and civil period boundaries (same Udaya convention as panchang). Birth time is not required — pass known Moon rashi via `rashi`, or omit for all 12.

**Scoring (`score_guide` on every response):** +1 Chandra balam; +1 Jupiter in 2/5/7/9/11; −1 Saturn or Rahu in 1/8/12. `tier` is `favorable` (≥1), `challenging` (≤−1), else `mixed`. Each sign includes `score_explain_en` / `score_explain_ne` breaking down contributions.

**Sectors:** `sectors.positive` / `sectors.cautious` map scored hits to life areas (e.g. Jupiter in 5th → creativity). `summary_en` / `summary_ne` are short UI lines from those lists. Multi-day periods average scores; factors/sectors keep items seen on ≥2 sample days. `transit` is a mid-period sunrise snapshot (illustrative).

### Seasons (`GET /v1/seasons`)

Tropical Sun cardinal points for one Gregorian **`year`** (required). Optional **`tz`** for display-only `time_local` (UTC `time` is authoritative). No lat/lon — geometric instant is global.

Scheme `tropical_sun_cardinals_v1`:

| `kind` | Tropical Sun lon | Typical season (N. hemisphere) |
|--------|------------------|--------------------------------|
| `vernal_equinox` | 0° | ~March |
| `summer_solstice` | 90° | ~June |
| `autumnal_equinox` | 180° | ~September |
| `winter_solstice` | 270° | ~December |

Not the same as nirayana **sankranti** (`/v1/sankranti`, `/v1/events`) — do not treat Makar/Karka ingress as solstice.
