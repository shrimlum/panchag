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

Daily panchang responses include `solar_month`, `next_sankranti`, `muhurtas`, `yogas`, and `day_flags` when available.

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

### Muhurta for purpose (`GET /v1/muhurta/for`)

Nepali Choghadiya-centric electional scoring for activities.

Query: `lat`, `lon`, `tz`, `date`, **`purpose`** (required), optional `birth_nakshatra` (1–27), `birth_rashi` (1–12), **`birth_date`** (`YYYY-MM-DD`, required for `namkaran`), `ayanamsa`.

Discover purpose IDs via `GET /v1/muhurta/purposes` (see [`data/electional/purposes.tsv`](../data/electional/purposes.tsv) for the full catalog). Notable gated purposes:

- **`marriage` / `engagement`** — calendar gates (forbidden lunar months, tithis, adhika; marriage also rejects Panchak)
- **`namkaran`** — requires `birth_date`; only life days **11 or 12** (birth day = day 1 in `tz`)
- **`medical`** — tagged `cultural_optional` (soft flag; scoring unchanged)

Response fields:

| Field | Meaning |
|-------|---------|
| `eligible` | Whether calendar gates passed for this civil date |
| `gate_reasons` | Why the day was rejected (when `eligible` is false) |
| `tags` | Purpose metadata (e.g. `cultural_optional`) |
| `life_day` | Computed life day when `birth_date` is provided |
| `expected_dates` | Suggested civil dates for allowed life days (Namkaran helper) |
| `windows` | Ranked intervals with `score`, `matched_rules`, choghadiya/hora/lagna context |

Scoring prefers Amrit/Shubh/Labh, subtracts Rahu/Yamaganda/Gulika/Dur and velas, boosts Abhijit/Vijaya/Amrit Kalam/etc., optional Tara filter.

### Eclipses (`GET /v1/eclipses`)

Query: `from`, `to` (required), optional `ayanamsa`, optional `lat` / `lon` / `tz`, optional `visible_only=true`.

Prefers Swiss `when_*` (`source: "se"`); geometry fallback when the adapter is not an `EclipseFinder`.

| Field | Contents |
|-------|----------|
| `kind` / `type` / `peak_time` | Solar or lunar; classification; UTC peak |
| `source` | `se` or `geometry` |
| `local` | When place set: visibility, magnitude, alts, `contacts` (first…fourth + local clocks) |
| `sutak` | `drik_common`: solar **12h** / lunar **9h** before first contact → end contact; `applies` is local visibility when place set, else true. Omitted without contacts |
| `moon_sign` | Sidereal Moon rashi at peak (`number` 1–12, `name`) |
| `viewing` | `drik_common`: solar never allowed; lunar allowed; `favourable` follows local visibility when place set |

### Muhurta purposes (`GET /v1/muhurta/purposes`)

Returns `{ "purposes": [{ "id", "name_en", "tags", "required_params", "description" }, …] }` for client discovery.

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
