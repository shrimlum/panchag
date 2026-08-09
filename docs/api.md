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
| `GET` | `/v1/muhurta/daily` | Muhurtas, Choghadiya, Hora |
| `GET` | `/v1/events` | Planetary ingress / stations / sankranti (`from`, `to`) |
| `GET` | `/v1/sankranti` | Next nirayana Sun sankranti |
| `GET` | `/v1/calendar/ad-to-bs` | Gregorian → Bikram Sambat |
| `GET` | `/v1/calendar/bs-to-ad` | Bikram Sambat → Gregorian |
| `GET` | `/v1/calendar/bs/year` | BS year overview |
| `GET` | `/v1/calendar/bs/month` | BS month grid |
| `GET` | `/v1/calendar/bs-adjustments` | Civil−astro adjustment summary |
| `GET` | `/v1/eclipses` | Approximate solar/lunar eclipses |
| `GET` | `/v1/places/search` | Geocode + timezone (`q`) |
| `GET` | `/v1/places/timezone` | Offline IANA timezone (`lat`, `lon`) |
| `POST` | `/v1/kundali` | Birth chart (Whole Sign), dignity, optional vargas/dasha |
| `POST` | `/v1/dasha/vimshottari` | Current dasha levels |
| `POST` | `/v1/shadbala` | Six-fold strength (first-pass) |
| `POST` | `/v1/ashtakavarga` | Bhinnashtakavarga + Sarvashtakavarga |
| `POST` | `/v1/match` | Ashta Koota 36-guna match |

Daily panchang responses include `solar_month` and `next_sankranti` when available.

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
