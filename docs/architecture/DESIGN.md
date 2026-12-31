# Panchang architecture — design decisions

Companion to the Mermaid C4 (levels 1–3) and sequence diagrams in [README.md](README.md).
These decisions describe **what we intentionally chose**; do not reverse them casually.

## How to render

- Open [README.md](README.md) in GitHub, GitLab, or any Markdown preview that supports Mermaid.
- Structure diagrams use Mermaid flowcharts for C4 levels 1–3. Sequences use `sequenceDiagram`.

## System shape (see diagrams)

| Diagram | Role |
|---------|------|
| [C1 Context](README.md#c1-context) | Actors + external systems |
| [C2 Containers](README.md#c2-containers) | API process, file stores, offline CLIs |
| [C3 API process](README.md#c3-api-process) | HTTP wiring + domain handlers / auth / services inside `cmd/api` |
| [C3 Domain / ephemeris](README.md#c3-domain--ephemeris) | Domain → ephemeris port → swe/fake |
| [C3 BS & festivals](README.md#c3-bs--festivals) | Civil BS, adjustments study, festival catalog |
| [Daily panchang](README.md#daily-panchang--festivals) | `/v1/panchang/daily` (+ festivals) |
| [Places search](README.md#places-search) | Nominatim + tzf enrichment |
| [Civil BS calendar](README.md#civil-bs-calendar) | Civil convert vs offline generate/verify/adjust |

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
- **Why:** Callers are services; end-user sessions belong to them.
- **Consequence:** Do not forward end-user login tokens; use a confidential M2M client listed in `API_ALLOWED_CLIENTS`.
- **Future:** Clients obtain tokens and call Connect RPCs under `/panchang.v1.*` with `Authorization: Bearer` (binary protobuf preferred).

### 4. Lat / lon / tz on every calculation

- **Decision:** Calc endpoints always take location explicitly. `places` (Nominatim + embedded tzf) is enrichment only.
- **Why:** Deterministic, cacheable requests; no hidden geocode on the hot path.
- **Consequence:** Clients must copy lat/lon/timezone from search into panchang/kundali calls.
- **Future:** Keep this contract even if a client caches place IDs.

### 5. Nepali civil BS ≠ astronomy (analog forecast)

- **Decision:** AD↔BS conversion uses civil month-length tables (`data/bs/reference`, scheme `nepali_civil_table`). BS 2000–2083 are NPNS/Gazette. BS 2084–2100 copy the most recent official year with the same sankranti month-length pattern (`AnalogMonthLengths`); 2098 has no historical analog and uses generated astro lengths. When official tables land, ingest them and re-project later years.
- **Why:** Nepal civil BS is NPNS-style; Samiti data is often current-year only. Pure astronomy diverges on border days (~±1). Analog matching backtests at ≥90% month agreement on 2070–2083.
- **Consequence:** Do not fold lunisolar/adhika into civil `bs`. API year views still report civil source because forecast rows live in the conversion table.
- **Future:** Expose forecast vs pinned on the API; patch reference when NPNS publishes 2084+.

### 5b. Classical amanta Chandramasa (AD)

- **Decision:** Daily `lunar_month` uses classical amanta (Sun rashi at defining new moon + adhika), scheme `amanta` — Drik amanta Chandramasa. Also expose `purnimanta_*` labels (Krishna paksha advances the name by one); Drik’s default day-page “Chandramasa” is often purnimanta for North India. Legacy `amanta_sun_sign` is fallback for frozen test doubles only.
- **Why:** AD-first complete panchang; festival `month_number` uses **amanta** numbers.
- **Consequence:** Janmashtami = amanta Shravana (5); civic “Bhadra” is the purnimanta label.
### 6. Sankranti observance (Drik-style)

- **Decision:** Most sankranti festival / saura month-1 civil days use the **local civil Y-M-D of the ingress moment** (Drik Mesha/Kanya listing: daytime and after-sunset-before-midnight share that Gregorian date). **Makara (Maghe)** uses Drik’s **sunset / Punya Kaal** rule: daytime Capricorn ingress → that civil day; after sunset → **next sunrise’s** civil day.
- **Why:** Drik publishes distinct Observation vs Transit dates for Makara when transit is after sunset; Mesha/Kanya festival listing stays on transit civil date.
- **Consequence:** Festival `anga_type=sankranti` and daily `solar_month.is_sankranti_day` share one engine (`internal/sankranti`). Maghe after-sunset nights (e.g. KTM 2027, CHI 2029) list the following morning.
- **Future:** Document any regional exceptions (Tamil Puthandu, Odisha midnight, Bengali rules) as explicit festival overrides, not silent engine forks.

### 7. Festivals: curated catalog first

- **Decision:** Prefer curated `data/festivals/festivals.tsv`. Runtime load is TSV (or TOML dir for legacy/import). Adyatithi import is filtered and must preserve existing IDs. Default match at sunrise (Udaya); curated Drik-aligned rules also use **Nishita** (Shivaratri; **Smarta Janmashtami** Ashtami–Rohini), **Pradosh** (Diwali/Lakshmi/Holika/Pradosha vrat/Yama Deepam), **Madhyahna** (Ganesh/Rama Navami/Basanta/**Akshaya**/**Radha**), **Aparahna** (Vijayadashami). Optional `kaala_fallbacks` try ordered alternate samples when the preferred kaala misses. Month calendars apply **vriddhi → first day** when consecutive sunrises share the target anga (`MatchCalendar`). `nija_only` / `adhika_only` honor amanta `Adhika` for **lunar** festivals; **solar sankranti** rows ignore lunar adhika gates. Daily tithi/nak/yoga expose `ends_at`. **Smarta Ekadashi** uses `internal/ekadashi` first Udaya, kshaya/Trisparsha, and alpa-Gauna (Dashami morning when the next Udaya leftover dies within 2 muhurtas / 96m). **Vaishnava Ekadashi** uses `priority=vaishnava` + Arunodaya via `internal/vaishnava` with Athirikta last-day and Paksha Vardhini → Mahadwadashi — **parallel IDs only**. Mahadwadashi *type* labels (`ClassifyMahadwadashi`) do not change observance. **Janmashtami** twins: `janmashtami_smarta` (Nishita) and `janmashtami_vaishnava` (Udaya Ashtami).
- **Why:** Nepal-focused product quality over dumping an entire third-party catalog; avoid SQLite as a second catalog format. Holika uses `holika_drik` (Bhadra-over / Punchha via `internal/bhadra` + `internal/holika`). For Nepal locations, list **hills Holi** (`holi-hills`, Purnima day) and **Terai/color Holi** (`holi-color`, +1) together; `nepal_only` is filtered outside Nepal.
- **Consequence:** New festivals are catalog edits (plus relative anchors like Gai Jatra), not one-off API hacks. Phase B goldens live under `testdata/drik/`.
- **Future:** Ethnic/regional calendars stay out of core until rules are explicit; Bhadra-gated Raksha trees; optional school-specific priority profiles; attach Mahadwadashi type labels onto `Match` when a UI needs them.

### 8. AGPL + NOTICE

- **Decision:** Combined work is AGPL-3.0; network users must get source. `NOTICE` tracks Swiss Ephemeris, sonill BS tables (MIT), OSM/Nominatim, jyotisha/adyatithi, tzf, etc.
- **Why:** SE free edition and project license obligations.
- **Consequence:** Private forks that offer the API still owe source; keep attributions when adding data sources.
- **Future:** Any new ephemeris or calendar data source needs a NOTICE update before merge.

### 9. Known approximations

- **Decision:** Eclipses prefer SE `when_*` when the adapter implements `EclipseFinder`; geometry remains the fake fallback. Global SE contacts are plumbed for Sutak without a place; local contacts win when the eclipse is locally visible. Sutak / viewing / moon-sign enrichment uses scheme `traditional`: fixed mean-prahar leads from **umbral** (lunar) or **first** (solar) contact — solar **12h**, lunar **9h**, `relaxed` kids/old/sick **3h** — ending at last contact; `applies` only when locally visible if place set. Lunar penumbral contacts are exposed in `local.contacts` for information only (not used for Sutak). Solar viewing never allowed; lunar `viewing` is ritual darshan text only — geographic visibility is `local.visible`; all 12 moon-sign impacts are on `rashi_impacts`. **Shadbala** is BPS/BPHS Ch.27 (Uccha, Saptavargaja, Ojhayugma, Kendradi, Drekkana; Dig; full Kala parts; Cheshta; Naisargika; Drik) plus **Bhava Bala**, in virupas with nested API parts (Whole Sign houses; Deep-exalt / Moolatrikona / compound friendship tables in `internal/dignity`). Lagna uses `Ephemeris.Ascendant` (`houses_ex` on Swiss, approx on fake); Whole Sign houses unchanged. Match applies `north_indian_common` Nadi/Bhakoot cancellations.
- **Why:** Match Nepal Panchang Jury / common Dharmashastra public guidance (4/3/1 mean prahars ≈ 12h/9h/3h) without inventing variable walk-back or claiming Drik parity. Keeps Sutak deterministic and easy to explain. Shadbala totals are classical-scale so required rupa thresholds are meaningful.
- **Consequence:** Check `lagna_source`, eclipse `source`, eclipse `sutak.scheme` / `sutak.relaxed` / `viewing.scheme`, and match `*_cancelled` fields. Sutak is omitted when first/end contacts are missing (geometry path). Clock-hour Sutak may differ from publishers that use sunrise-based variable prahars. Shadbala component magnitudes are **virupas** (breaking vs prior first-pass rupa heuristics); clients should use `total_rupa` / `required_rupas` and nested `*_parts`.
- **Future:** Ishta/Kashta Phala; more cancellation schools; optional variable-prahar or varna-based Sutak as new scheme ids (not silent forks).

### 10. HTTP package layout (same package, split by concern)

- **Decision:** Keep all HTTP types in package `api`. `server.go` holds only `Deps`, `Server`, and `NewServer` route registration (probes + Connect service handlers). Connect RPC implementations live in `connect_*.go`; domain↔proto mapping in `convert.go`. Probe JSON helpers live in `respond.go`; error mapping in `errors.go` / `connect_errors.go`; middleware stays in `middleware.go`. Protobuf contracts live under `proto/panchang/v1` with committed codegen in `gen/`.
- **Why:** Typed client contracts without a third-party router; domain packages stay proto-free.
- **Consequence:** Add new RPCs in `.proto`, run `make proto`, implement the Connect method, register in `NewServer`.
- **Tests:** API tests are split by service (`*_api_test.go`), with shared setup in `server_test.go`; still no separate `handlers` package unless surface growth demands it.

### 11. Rashifal Moon-sign gochara (first-pass)

- **Decision:** `RashifalService/{Daily,Weekly,Monthly,Yearly}` exposes structured janma-Chandra gochara under scheme `moon_sign_gochara_v2`: numeric score/tier, `score_guide` + per-sign `score_explain_*`, life-sector `sectors.positive` / `sectors.cautious`, fixed Drik-aligned `topics[]` cards (`health` / `finance` / `family` / `love` / `career` with status + short blurbs), and short `summary_*` (no long narrative). Periods use **Gregorian** windows (week Mon–Sun in caller `tz`). Evaluation samples local sunrise; multi-day routes average scores. Whole-sign house impact at a fixed instant does not vary by reader location — place only sets sunrise / civil bounds.
- **Why:** Newspaper-style 12-up fits Nepali Moon-sign Rashifal; topic cards give clients stable life-area UI without claiming editorial phalit parity. Keep astronomy and explainable heuristics in this API and leave longer prose to clients if needed.
- **Consequence:** Scores are popular heuristics (Chandra balam + Jupiter/Saturn/Rahu house rules), not classical phalit parity. Topics are derived from the same sector hits (cautious wins). Birth chart ingestion stays out of scope unless a later scheme is added.
- **Future:** Optional richer templates; dated transit windows; BS month/year windows; Suggestion tips; more graha rules under a new scheme id.

### 12. Tropical equinox / solstice

- **Decision:** `EventsService/ListSeasons` returns four tropical Sun cardinals (`tropical_sun_cardinals_v1`) via `sidereal + ayanamsa` reconstruction. Separate from nirayana sankranti. Optional `tz` is display-only.
- **Why:** Clients need astronomical season markers without conflating them with Makar/Karka sankranti.
- **Consequence:** Times are UTC instants; no local Udaya observance shift in v1.
- **Future:** Optional Swiss-native tropical flag; observance-day helpers.

---

## Non-goals (for now)

- C4 Level 4 (code) diagrams
- Applying civil−astro adjustments on the live AD↔BS path
- Embedding lunisolar adhika māsa in the Nepali civil BS module
- End-user OAuth on this service (callers own that)
- Introducing a third-party HTTP router or handler registry for `internal/api`
