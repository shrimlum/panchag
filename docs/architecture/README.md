# Architecture diagrams

Mermaid **C4** (Context → Container → Component) and **sequence** diagrams for the existing Panchang design. GitHub and other Markdown viewers render these blocks inline.

Project overview: [README](../../README.md). API and ops guides: [api.md](../api.md), [development.md](../development.md).

See [DESIGN.md](DESIGN.md) for recorded design decisions (civil BS vs astronomy, ephemeris ports, auth, festivals, …).

## C4 structure

| Level | Diagram |
|-------|---------|
| C1 Context | [C1 Context](#c1-context) |
| C2 Containers | [C2 Containers](#c2-containers) |
| C3 API process | [C3 API process](#c3-api-process) — `internal/api` wiring + domain handlers (see DESIGN §10) |
| C3 Domain / ephemeris | [C3 Domain / ephemeris](#c3-domain--ephemeris) |
| C3 BS & festivals | [C3 BS & festivals](#c3-bs--festivals) |

## Sequences

| Flow | Diagram |
|------|---------|
| Daily panchang (+ festivals) | [Daily panchang](#daily-panchang--festivals) |
| Places search | [Places search](#places-search) |
| Civil BS convert + offline adjust pipeline | [Civil BS calendar](#civil-bs-calendar) |

## Render

Open this file in GitHub, GitLab, or any Markdown preview that supports Mermaid. No extra toolchain is required.

## C1 Context

```mermaid
flowchart TB
  client(["API client<br/>OAuth2 client_credentials via Connect"])
  ops(["Ops / maintainer<br/>offline bs-* and festival catalog tools"])
  panchang["Panchang API<br/>Hindu panchang, festivals, Jyotish, Nepali civil BS"]
  idp["OIDC IdP<br/>M2M JWTs / JWKS"]
  nominatim["Nominatim<br/>OSM place search"]
  se[("Swiss Ephemeris files<br/>SE_EPHE_PATH, -tags swiss")]
  otel["OpenTelemetry Collector / backend<br/>OTLP traces and metrics"]

  client -->|"Connect protobuf + Bearer"| panchang
  ops -->|"CLI tools + files"| panchang
  panchang -->|"Validate JWT / JWKS"| idp
  panchang -->|"Geocode places / HTTP"| nominatim
  panchang -->|"Read planetary positions / CGO"| se
  panchang -->|"Export telemetry / OTLP"| otel
```

## C2 Containers

Runtime API:

```mermaid
flowchart LR
  client(["API client"]) -->|"HTTPS /v1 + Bearer"| api["API process<br/>Go, cmd/api<br/>panchang, festivals, kundali, BS, places"]
  api -->|"Validate token / JWKS"| idp["OIDC IdP"]
  api -->|"Search places / HTTP"| nominatim["Nominatim"]
  api -->|"Ephemeris, swiss build / CGO"| se[("Swiss Ephemeris files<br/>SE_EPHE_PATH")]
  api -->|"Load month lengths"| bs_civil[("Civil BS tables<br/>data/bs/reference")]
  api -->|"Load festival rules"| fest_data[("Festival catalog<br/>data/festivals")]
  api -->|"Optional adjustments summary"| bs_study[("BS study artifacts<br/>generated + adjustments.json")]
```

Offline tools:

```mermaid
flowchart LR
  ops(["Ops / maintainer"]) -->|"CLI"| tools["Offline tools<br/>bs-generate, bs-verify,<br/>bs-adjustments, festivals-import/dump"]
  tools -->|"Generate BS from sankranti"| se[("Swiss Ephemeris files<br/>SE_EPHE_PATH")]
  tools -->|"Verify against civil"| bs_civil[("Civil BS tables<br/>data/bs/reference")]
  tools -->|"Write generated + adjustments"| bs_study[("BS study artifacts<br/>generated + adjustments.json")]
  tools -->|"Import / dump catalog"| fest_data[("Festival catalog<br/>data/festivals")]
```

## C3 API process

```mermaid
flowchart TB
  subgraph api["API process (cmd/api)"]
    cfg["Config<br/>internal/config"]
    http["HTTP Server<br/>internal/api<br/>routes, probes, timeouts"]
    authc["Auth<br/>internal/auth"]
    cachec["GET Cache<br/>internal/cache"]
    panchang["Panchang<br/>internal/panchang"]
    fest["Festival<br/>internal/festival"]
    muhurta["Muhurta<br/>internal/muhurta"]
    sankranti["Sankranti<br/>internal/sankranti"]
    kundali["Kundali+<br/>kundali / varga / dasha"]
    bs["BS Calendar<br/>internal/bs"]
    places["Places<br/>internal/places"]
    eph["Ephemeris port<br/>internal/ephemeris"]
  end

  cfg -->|"Options at wiring"| http
  http -->|"Protect /v1"| authc
  http -->|"Wrap GETs when enabled"| cachec
  http -->|"Daily"| panchang
  http -->|"Festivals"| fest
  http -->|"Muhurta"| muhurta
  http -->|"Sankranti / events"| sankranti
  http -->|"Kundali, dasha, shadbala, match"| kundali
  http -->|"AD↔BS / adjustments"| bs
  http -->|"Search / timezone"| places
  fest -->|"Angas for day"| panchang
  panchang -->|"Solar month / next ingress"| sankranti
  panchang -->|"Sunrise, longitudes"| eph
  muhurta -->|"Day bounds"| eph
  sankranti -->|"Sun longitude"| eph
  kundali -->|"Birth chart positions"| eph
```

## C3 Domain / ephemeris

```mermaid
flowchart TB
  subgraph domain["Domain calculation layer"]
    panchang["Panchang Service<br/>internal/panchang"]
    anga["Anga<br/>internal/anga"]
    sankranti["Sankranti Service<br/>internal/sankranti"]
    muhurta["Muhurta<br/>internal/muhurta"]
    planets["Planets<br/>internal/planets"]
    eclipse["Eclipse<br/>internal/eclipse"]
    kundali["Kundali family<br/>charts, dasha, shadbala, match"]
    eph_if["Ephemeris interface<br/>internal/ephemeris"]
    swe["Swiss adapter<br/>internal/ephemeris/swe"]
    fake["Fake adapter<br/>internal/ephemeris/fake"]
  end

  se[("Swiss Ephemeris files<br/>SE_EPHE_PATH")]

  panchang -->|"Compute angas at sunrise"| anga
  panchang -->|"Saura month / next sankranti"| sankranti
  panchang -->|"Embed day muhurtas"| muhurta
  panchang -->|"Sunrise / sunset / positions"| eph_if
  anga -->|"Sun/Moon longitudes"| eph_if
  sankranti -->|"Sun longitude search"| eph_if
  muhurta -->|"Day length anchors"| eph_if
  planets -->|"Body longitudes"| eph_if
  eclipse -->|"Geometry"| eph_if
  kundali -->|"Natal positions"| eph_if
  eph_if -->|"Production binding"| swe
  eph_if -->|"Dev/test binding"| fake
  swe -->|"Read ephemeris data"| se
```

Domain packages must not import swe CGO. Wire the adapter in `cmd/api` only.

## C3 BS & festivals

```mermaid
flowchart TB
  subgraph runtime["Runtime calendars and observances"]
    bs_svc["BS Service<br/>internal/bs"]
    bs_cal["Calendar tables<br/>nepali_civil_table"]
    bs_adj["Adjustments<br/>civil−astro study"]
    fest_svc["Festival Service<br/>internal/festival"]
    fest_load["Catalog loader<br/>TSV → DB → TOML"]
    sankranti["Sankranti<br/>internal/sankranti"]
    panchang["Panchang<br/>internal/panchang"]
  end

  subgraph offline["Offline tools"]
    gen["bs-generate"]
    ver["bs-verify"]
    adj_cmd["bs-adjustments"]
  end

  ref[("reference/calendar-data.json<br/>civil SoT")]
  genf[("generated/calendar-data.json<br/>astro study")]
  adjf[("adjustments.json<br/>civil − astro")]
  festf[("festivals.tsv<br/>curated catalog")]

  bs_svc -->|"Convert"| bs_cal
  bs_cal -->|"Read month lengths"| ref
  bs_svc -->|"Optional summary for API"| bs_adj
  bs_adj -->|"Load book"| adjf
  fest_svc -->|"Boot"| fest_load
  fest_load -->|"Load catalog"| festf
  fest_svc -->|"Day angas"| panchang
  fest_svc -->|"Sankranti-day festivals"| sankranti
  gen -->|"Write"| genf
  ver -->|"Read generated"| genf
  ver -->|"Read civil"| ref
  adj_cmd -->|"Read generated"| genf
  adj_cmd -->|"Read civil"| ref
  adj_cmd -->|"Write deltas"| adjf
```

Runtime conversion does not use generated tables or `ApplyAdjustments`. Astro + deltas are for pattern study toward possible future self-tune.

## Daily panchang (+ festivals)

```mermaid
sequenceDiagram
title Sequence — GET /v1/panchang/daily (and festivals reuse)

actor Client
participant API as api.Server
participant Auth as auth
participant IdP as OIDC JWKS
participant Cache as cache.TTL
participant Panchang as panchang.Service
participant Anga as anga
participant Eph as ephemeris (swe|fake)
participant Sank as sankranti.Service
participant Fest as festival.Service

Note over Client,Fest: Authenticated daily panchang

Client->>API: GET /v1/panchang/daily?lat&lon&tz&date<br/>Authorization: Bearer
API->>Auth: ValidateM2M(token)
Auth->>IdP: Fetch/verify JWKS (as needed)
IdP-->>Auth: keys / OK
Auth-->>API: claims OK

alt cache hit (GET TTL enabled)
  API->>Cache: Lookup
  Cache-->>API: cached JSON
  API-->>Client: 200 DailyResult
else cache miss / disabled
  API->>Panchang: Daily(lat, lon, tz, date, ayanamsa)
  Panchang->>Eph: Sunrise / Sunset / Moonrise…
  Eph-->>Panchang: JD times
  Panchang->>Anga: Tithi, Nakshatra, Yoga, Karana, Vara, LunarMonth
  Anga->>Eph: Sun/Moon longitudes
  Eph-->>Anga: positions
  Anga-->>Panchang: angas
  Panchang->>Sank: SauraMonth + NextSankranti
  Sank->>Eph: Sun longitude search
  Eph-->>Sank: ingress
  Sank-->>Panchang: solar_month / next_sankranti
  Panchang-->>API: DailyResult
  API->>Cache: Store (if enabled)
  API-->>Client: 200 DailyResult
end

Note over Client,Eph: Domain never calls IdP.<br/>lat/lon/tz are required on the calc request<br/>(places search is a separate enrichment flow).

Note over Client,Fest: Optional: festivals for same civil day

Client->>API: GET /v1/festivals?lat&lon&tz&date
API->>Auth: ValidateM2M
Auth-->>API: OK
API->>Fest: FestivalsForDay
Fest->>Panchang: Daily angas (sunrise / optional Nishita)
Panchang-->>Fest: angas + solar_month
Fest->>Fest: Match catalog rules<br/>(TSV loaded at boot)
Fest-->>API: matched festivals
API-->>Client: 200
```

## Places search

```mermaid
sequenceDiagram
title Sequence — GET /v1/places/search

actor Client
participant API as api.Server
participant Auth as auth
participant IdP as OIDC JWKS
participant Places as places.Service
participant Nom as Nominatim
participant TZF as tzf (offline)

Client->>API: GET /v1/places/search?q&limit<br/>Authorization: Bearer
API->>Auth: ValidateM2M(token)
Auth->>IdP: JWKS / verify
IdP-->>Auth: OK
Auth-->>API: claims OK

API->>Places: Search(q, limit)
Places->>Nom: HTTP geocode
Nom-->>Places: candidates (lat, lon, display name)
loop each result (or primary)
  Places->>TZF: Timezone(lat, lon)
  TZF-->>Places: IANA timezone
end
Places-->>API: places with lat/lon/timezone
API-->>Client: 200

Note over Client,TZF: Places is UX enrichment only.<br/>Subsequent /v1/panchang/daily (etc.) must<br/>pass lat/lon/tz explicitly — calc services<br/>do not call Nominatim.

Note over Client,TZF: Related: offline timezone only

Client->>API: GET /v1/places/timezone?lat&lon
API->>Auth: ValidateM2M
Auth-->>API: OK
API->>Places: Timezone(lat, lon)
Places->>TZF: Lookup
TZF-->>Places: IANA
Places-->>API: timezone
API-->>Client: 200
```

## Civil BS calendar

```mermaid
sequenceDiagram
title Sequence — Civil BS conversion (runtime) + study pipeline (offline)

actor Client
participant API as api.Server
participant Auth as auth
participant BS as bs.Service
participant Civil as data/bs/reference (civil)

actor Ops
participant Gen as bs-generate
participant SE as sankranti + SE
participant Astro as data/bs/generated
participant Ver as bs-verify
participant Adj as bs-adjustments
participant Book as data/bs/adjustments.json

Note over Client,Civil: Runtime: AD ↔ BS (civil tables only)

Client->>API: GET /v1/calendar/ad-to-bs?date=YYYY-MM-DD
API->>Auth: ValidateM2M
Auth-->>API: OK
API->>BS: FromAD(date)
BS->>Civil: month lengths (loaded at boot)
Civil-->>BS: calendar
BS-->>API: BS date (scheme=nepali_civil_table)
API-->>Client: 200

Client->>API: GET /v1/calendar/bs-to-ad?bs=YYYY-MM-DD
API->>BS: ToAD(bs)
BS->>Civil: walk month lengths
BS-->>API: Gregorian date
API-->>Client: 200

Note over BS,Civil: No ephemeris on the convert path.<br/>Generated tables and ApplyAdjustments<br/>are not used for API conversion today.

Client->>API: GET /v1/calendar/bs-adjustments
API->>BS: Adjustments() summary
BS-->>API: civil−astro stats (if loaded)
API-->>Client: 200

Note over Ops,Book: Offline: generate → verify → adjustments (study)

Ops->>Gen: go run -tags swiss ./cmd/bs-generate
Gen->>SE: sankranti month lengths
SE-->>Gen: lengths
Gen->>Astro: write calendar-data.json

Ops->>Ver: go run ./cmd/bs-verify
Ver->>Astro: read generated
Ver->>Civil: read reference
Ver-->>Ops: month-length / day agreement report

Ops->>Adj: go run ./cmd/bs-adjustments
Adj->>Astro: read
Adj->>Civil: read
Adj->>Book: write civil − astro deltas
Adj-->>Ops: summary (+1 / −1 counts)

Note over Ops,Book: Future: once the border-day pattern is<br/>understood, ApplyAdjustments(astro, book)<br/>may become a conversion source —<br/>not enabled for API yet.
```
