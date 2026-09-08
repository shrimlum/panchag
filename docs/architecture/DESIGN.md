# Panchang architecture — design decisions

Companion to the PlantUML C4 (levels 1–3) and sequence diagrams in this folder.
These decisions describe **what we intentionally chose**; do not reverse them casually.

## How to render

- **IDE:** PlantUML plugin; open any `.puml` (C4 files need network for the C4-PlantUML `!include` URLs, or vendor the includes locally).
- **CLI:** `plantuml docs/architecture/*.puml` (Java PlantUML).
- Structure diagrams use [C4-PlantUML](https://github.com/plantuml-stdlib/C4-PlantUML). Sequences use plain PlantUML.

## System shape (see diagrams)

| Diagram | Role |
|---------|------|
| [c1-context.puml](c1-context.puml) | Actors + external systems |
| [c2-containers.puml](c2-containers.puml) | API process, file stores, offline CLIs |
| [c3-api-components.puml](c3-api-components.puml) | HTTP wiring + domain handlers / auth / services inside `cmd/api` |
| [c3-domain-components.puml](c3-domain-components.puml) | Domain → ephemeris port → swe/fake |
| [c3-bs-festivals.puml](c3-bs-festivals.puml) | Civil BS, adjustments study, festival catalog |
| [seq-daily-panchang.puml](seq-daily-panchang.puml) | `/v1/panchang/daily` (+ festivals) |
| [seq-places-search.puml](seq-places-search.puml) | Nominatim + tzf enrichment |
| [seq-bs-calendar.puml](seq-bs-calendar.puml) | Civil convert vs offline generate/verify/adjust |

---

## Design decisions

### 1. Ephemeris behind a port (ports/adapters)

- **Decision:** Domain packages (`panchang`, `anga`, `sankranti`, `kundali`, …) depend only on `internal/ephemeris` interfaces. Swiss CGO lives solely in `internal/ephemeris/swe`.
- **Why:** Keep astronomy logic testable without CGO; isolate AGPL/SE binding and build tags.
- **Consequence:** Wire `swe` or `fake` in `cmd/api` (and tools), never from domain imports.
- **Future:** Additional backends (e.g. pure Go) plug in as adapters without rewriting domain.

### 2. Fake ephemeris by default

- **Decision:** Default `go test` / bare `go run` use `internal/ephemeris/fake`. Local API smoke and production use `-tags swiss` + `SE_EPHE_PATH` via Podman/Docker (`REQUIRE_SWISS=true`). Optional `REQUIRE_SWISS` fails boot without Swiss.
- **Why:** Fast CI and local smoke without native toolchain.
- **Consequence:** Golden / Drik fidelity tests must opt into Swiss explicitly.
- **Future:** Pin more Drik expect values under `testdata/drik/` once SE runs are stable.

### 3. Auth outside the domain

- **Decision:** OIDC M2M (`client_credentials`) validation in `internal/auth`, injected as HTTP middleware. Domain services are auth-free. Probes (`/live`, `/ready`, `/health`) stay unauthenticated.
- **Why:** This API is BFF-facing; end-user sessions belong upstream.
- **Consequence:** Do not forward end-user login tokens; use a confidential M2M client listed in `API_ALLOWED_CLIENTS`.
- **Future:** A public BFF obtains tokens and calls `/v1` with `Authorization: Bearer`.

### 4. Lat / lon / tz on every calculation

- **Decision:** Calc endpoints always take location explicitly. `places` (Nominatim + embedded tzf) is enrichment only.
- **Why:** Deterministic, cacheable requests; no hidden geocode on the hot path.
- **Consequence:** Clients must copy lat/lon/timezone from search into panchang/kundali calls.
- **Future:** Keep this contract even if a BFF caches place IDs.

### 5. Nepali civil BS ≠ astronomy (forecast later)

- **Decision:** AD↔BS conversion uses civil month-length tables (`data/bs/reference`, scheme `nepali_civil_table`) today. Sankranti-generated calendars and `adjustments.json` (civil − astro) support pattern study and a future **forecast** overlay; when official tables land, ingest and correct.
- **Why:** Nepal civil BS is NPNS-style; Samiti data is often current-year only. Pure astronomy diverges on border days (~±1).
- **Consequence:** Do not fold lunisolar/adhika into civil `bs`. Mark forecast vs pinned civil when forecast ships.
- **Future:** `ApplyAdjustments(astro, pattern)` for years without official tables; patch reference when wrong.

### 5b. Classical amanta Chandramasa (AD)

- **Decision:** Daily `lunar_month` uses classical amanta (Sun rashi at defining new moon + adhika), scheme `amanta` — Drik amanta Chandramasa. Also expose `purnimanta_*` labels (Krishna paksha advances the name by one); Drik’s default day-page “Chandramasa” is often purnimanta for North India. Legacy `amanta_sun_sign` is fallback for frozen test doubles only.
- **Why:** AD-first complete panchang; festival `month_number` uses **amanta** numbers.
- **Consequence:** Janmashtami = amanta Shravana (5); civic “Bhadra” is the purnimanta label.
### 6. Sankranti observance (Drik-style)

- **Decision:** If nirayana Sun ingress falls after sunset, observance uses the next Udaya (sunrise) day. Saura month and sankranti-day festivals follow that rule.
- **Why:** Align with Drik-class published practice used for Maghe/Saune/Baisakh-style markers.
- **Consequence:** Festival `anga_type=sankranti` and daily `solar_month.is_sankranti_day` share one engine (`internal/sankranti`).
- **Future:** Document any regional exceptions as explicit festival overrides, not silent engine forks.

### 7. Festivals: curated catalog first

- **Decision:** Prefer curated `data/festivals/festivals.tsv`. Runtime load is TSV (or TOML dir for legacy/import). Adyatithi import is filtered and must preserve existing IDs. Default match at sunrise (Udaya = puurvaviddha civil day for curated rules); Nishita optional. Month calendars apply **vriddhi → first day** when consecutive sunrises share the target anga (`MatchCalendar`). `nija_only` / `adhika_only` honor amanta `Adhika`. Daily tithi/nak/yoga expose `ends_at`. **Vaishnava Ekadashi** (monthly + named twins) uses `priority=vaishnava` + Arunodaya via `internal/vaishnava` — **parallel IDs only**, never replacing Smarta Udaya rows; API returns both for display. Full multi-kaala school trees beyond Ekadashi still deferred.
- **Why:** Nepal-focused product quality over dumping an entire third-party catalog; avoid SQLite as a second catalog format.
- **Consequence:** New festivals are catalog edits (plus relative anchors like Gai Jatra), not one-off API hacks. Phase B goldens live under `testdata/drik/`.
- **Future:** Ethnic/regional calendars stay out of core until rules are explicit; optional kshaya / school-specific priority trees for non-Ekadashi festivals.

### 8. AGPL + NOTICE

- **Decision:** Combined work is AGPL-3.0; network users must get source. `NOTICE` tracks Swiss Ephemeris, sonill BS tables (MIT), OSM/Nominatim, jyotisha/adyatithi, tzf, etc.
- **Why:** SE free edition and project license obligations.
- **Consequence:** Private forks that offer the API still owe source; keep attributions when adding data sources.
- **Future:** Any new ephemeris or calendar data source needs a NOTICE update before merge.

### 9. Known approximations

- **Decision:** Eclipses prefer SE `when_*` when the adapter implements `EclipseFinder`; geometry remains the fake fallback. Global SE contacts are plumbed for Sutak without a place; local contacts win when the eclipse is locally visible. Sutak / viewing / moon-sign enrichment uses scheme `traditional`: fixed mean-prahar leads from **umbral** (lunar) or **first** (solar) contact — solar **12h**, lunar **9h**, `relaxed` kids/old/sick **3h** — ending at last contact; `applies` only when locally visible if place set. Lunar penumbral contacts are exposed in `local.contacts` for information only (not used for Sutak). Solar viewing never allowed; lunar `viewing` is ritual darshan text only — geographic visibility is `local.visible`; all 12 moon-sign impacts are on `rashi_impacts`. Shadbala is still first-pass (uchcha degree tweak only). Lagna uses `Ephemeris.Ascendant` (`houses_ex` on Swiss, approx on fake); Whole Sign houses unchanged. Match applies `north_indian_common` Nadi/Bhakoot cancellations.
- **Why:** Match Nepal Panchang Jury / common Dharmashastra public guidance (4/3/1 mean prahars ≈ 12h/9h/3h) without inventing variable walk-back or claiming Drik parity. Keeps Sutak deterministic and easy to explain.
- **Consequence:** Check `lagna_source`, eclipse `source`, eclipse `sutak.scheme` / `sutak.relaxed` / `viewing.scheme`, and match `*_cancelled` fields. Sutak is omitted when first/end contacts are missing (geometry path). Clock-hour Sutak may differ from publishers that use sunrise-based variable prahars.
- **Future:** Fuller BPS shadbala; more cancellation schools; optional variable-prahar or varna-based Sutak as new scheme ids (not silent forks).

### 10. HTTP package layout (same package, split by concern)

- **Decision:** Keep all HTTP types in package `api`. `server.go` holds only `Deps`, `Server`, and `NewServer` route registration (`HandleFunc`). Handlers live in domain-focused files (`handlers_panchang.go`, `handlers_calendar.go`, `handlers_events.go`, `handlers_chart.go`, `handlers_places.go`, `handlers_meta.go`, `handlers_rashifal.go`, `handlers_seasons.go`). Shared query/body parsing and JSON helpers live in `parse.go` and `respond.go`; client/calc error mapping stays in `errors.go`; middleware stays in `middleware.go`.
- **Why:** A single multi-hundred-line handler file is hard to navigate; splitting by domain keeps stdlib `ServeMux` wiring obvious without a router framework or extra packages.
- **Consequence:** Add new routes in `NewServer` and implement the handler next to its domain file; reuse `parseLocQuery`, `parseDateRange`, `decodeBirthBody`, etc. instead of re-parsing inline.
- **Future:** Optionally split `server_test.go` to mirror handler files; still no separate `handlers` package unless API surface growth demands it.

### 11. Rashifal Moon-sign gochara (first-pass)

- **Decision:** `/v1/rashifal/{daily,weekly,monthly,yearly}` exposes structured janma-Chandra gochara under scheme `moon_sign_gochara_v2`: numeric score/tier, `score_guide` + per-sign `score_explain_*`, life-sector `sectors.positive` / `sectors.cautious`, and short `summary_*` (no long narrative). Periods use **Gregorian** windows (week Mon–Sun in caller `tz`). Evaluation samples local sunrise; multi-day routes average scores. Whole-sign house impact at a fixed instant does not vary by reader location — place only sets sunrise / civil bounds.
- **Why:** Newspaper-style 12-up fits Nepali Moon-sign Rashifal; keep astronomy and explainable heuristics in this API and leave longer prose to the BFF if needed.
- **Consequence:** Scores are popular heuristics (Chandra balam + Jupiter/Saturn/Rahu house rules), not classical phalit parity. Birth chart ingestion stays out of scope unless a later scheme is added.
- **Future:** Optional richer templates; BS month/year windows; more graha rules under a new scheme id.

### 12. Tropical equinox / solstice

- **Decision:** `GET /v1/seasons?year=` returns four tropical Sun cardinals (`tropical_sun_cardinals_v1`) via `sidereal + ayanamsa` reconstruction. Separate from nirayana sankranti. Optional `tz` is display-only.
- **Why:** Clients need astronomical season markers without conflating them with Makar/Karka sankranti.
- **Consequence:** Times are UTC instants; no local Udaya observance shift in v1.
- **Future:** Optional Swiss-native tropical flag; observance-day helpers.

---

## Non-goals (for now)

- C4 Level 4 (code) diagrams
- Applying civil−astro adjustments on the live AD↔BS path
- Embedding lunisolar adhika māsa in the Nepali civil BS module
- End-user OAuth on this service (BFF owns that)
- Introducing a third-party HTTP router or handler registry for `internal/api`
