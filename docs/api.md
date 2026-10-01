# API overview

Panchang exposes a **Connect** (Protobuf + JSON) HTTP API under package `panchang.v1`. Keep it on a private network; terminate TLS at the edge. Callers (BFF) should use OAuth2 **client_credentials** (M2M) when auth is enabled — see [development.md](development.md#oauth-m2m).

Default ayanamsa: **Lahiri**. Calculations take **`lat` / `lon` / `tz`** on the request (usually nested under `location`); place search is only a helper to obtain those.

Contract source of truth: [`proto/panchang/v1/*.proto`](../proto/panchang/v1/). Generated Go lives in [`gen/panchang/v1`](../gen/panchang/v1/). Regenerate with `make proto`.

## Probes (no auth)

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/live` or `/health` | Liveness |
| `GET` | `/ready` | Readiness (auth config, festival rules; Swiss when required) |

## Connect RPCs

Unary RPCs use **POST** to `/panchang.v1.<Service>/<Method>`.

- **Protobuf (default for BFF):** `Content-Type: application/proto`
- **JSON (curl / scripts):** `Content-Type: application/json`

Auth: `Authorization: Bearer <m2m-token>` on all `/panchang.v1.*` procedures.

### Meta

| RPC | Purpose |
|-----|---------|
| `MetaService/GetLicense` | AGPL / source notice |

### Panchang / festivals

| RPC | Purpose |
|-----|---------|
| `PanchangService/GetDaily` | Daily panchang (`location`) |
| `PanchangService/GetFestivalsDay` | Festivals for a day |
| `PanchangService/GetFestivalsMonth` | Month calendar with festivals (`year`, `month`) |

### Muhurta / electional

| RPC | Purpose |
|-----|---------|
| `MuhurtaService/GetDaily` | Core muhurtas, Choghadiya, Hora, highlights |
| `MuhurtaService/ForPurpose` | Ranked windows for a purpose |
| `MuhurtaService/Month` | Best eligible days in a Gregorian month |
| `MuhurtaService/ListPurposes` | Supported electional purposes |

### Events / sky

| RPC | Purpose |
|-----|---------|
| `EventsService/ListEvents` | Planetary ingress / stations / sankranti |
| `EventsService/NextSankranti` | Next nirayana Sun sankranti |
| `EventsService/ListEclipses` | Solar/lunar eclipses + Sutak / viewing |
| `EventsService/ListSeasons` | Tropical equinoxes & solstices |

### BS calendar

| RPC | Purpose |
|-----|---------|
| `CalendarService/AdToBs` | Gregorian → Bikram Sambat |
| `CalendarService/BsToAd` | Bikram Sambat → Gregorian |
| `CalendarService/BsYear` | BS year overview |
| `CalendarService/BsMonth` | BS month grid |
| `CalendarService/BsAdjustments` | Civil−astro adjustment summary |

### Places

| RPC | Purpose |
|-----|---------|
| `PlacesService/Search` | Geocode + timezone (`q`) |
| `PlacesService/LookupTimezone` | Offline IANA timezone (`lat`, `lon`) |

### Charts / astrology

| RPC | Purpose |
|-----|---------|
| `ChartService/CastKundali` | Birth chart (Whole Sign), optional vargas/dasha |
| `ChartService/Vimshottari` | Current path through sookshma + full nested mahadasha tree (120y cycle) |
| `ChartService/Shadbala` | BPS/BPHS Ch.27 six-fold strength (virupa nested parts) + Bhava Bala |
| `ChartService/Ashtakavarga` | Bhinnashtakavarga + Sarvashtakavarga |
| `ChartService/Match` | Ashta Koota 36-guna match |

**Shadbala:** nested `*_parts` and six top-level balas are **virupas** (60 = 1 rupa). Prefer `components.total_rupa` vs `required_rupas` for strength. Includes `sthana_parts`, `kala_parts`, `dig_parts`, `cheshta_parts`, `drik_parts`, and `bhavas` (12 houses). Required rupas: Sun 6.5, Moon 6.0, Mars 5.0, Mercury 7.0, Jupiter 6.5, Venus 5.5, Saturn 5.0.

### Rashifal

| RPC | Purpose |
|-----|---------|
| `RashifalService/Daily` | Moon-sign gochara for a civil day |
| `RashifalService/Weekly` | Gregorian Mon–Sun week aggregation |
| `RashifalService/Monthly` | Gregorian month aggregation |
| `RashifalService/Yearly` | Gregorian year aggregation |

Scheme `moon_sign_gochara_v2`. Each sign includes overall `score` / `tier`, `sectors`, short `summary_*` / `score_explain_*`, and a fixed **`topics[]`** life-area card list (always five):

| Topic `id` | Houses (from janma) | Labels |
|------------|---------------------|--------|
| `health` | 1, 6, 8 | Health / स्वास्थ्य |
| `finance` | 2, 11, 12 | Finance / वित्त |
| `family` | 2, 4 | Family / परिवार |
| `love` | 5, 7 | Love / प्रेम |
| `career` | 9, 10 | Career / व्यवसाय |

Each topic has `status` (`positive` \| `cautious` \| `neutral`), `drivers` (e.g. `jupiter_5`, `saturn_1`), and one-line `blurb_en` / `blurb_ne`. Status prefers cautious over positive when both apply. Not Drik-length narrative and not dated transit windows.

## Example (Connect JSON)

```bash
curl -sS -X POST http://127.0.0.1:8080/panchang.v1.PanchangService/GetDaily \
  -H 'Content-Type: application/json' \
  -d '{"location":{"lat":27.7172,"lon":85.324,"tz":"Asia/Kathmandu","date":"2024-01-15"}}'
```

## BFF client

Prefer the generated Connect client against the same `.proto` files (binary protobuf on the cluster path). See [docs/bff-client.md](bff-client.md).

## Caching

- **Redis compute cache** still covers panchang/muhurta daily blobs (`panchang:daily:v2:*`).
- In-process **HTTP GET TTL cache** does not apply to Connect (POST). Rely on Redis + BFF caching for hot responses.

More detail: [caching.md](caching.md). Festival / muhurta field semantics from the former REST docs remain valid on the corresponding RPC response messages.
