# Architecture diagrams

PlantUML **C4** (Context → Container → Component) and **sequence** diagrams for the existing Panchang design.

Project overview: [README](../../README.md). API and ops guides: [api.md](../api.md), [development.md](../development.md).

See [DESIGN.md](DESIGN.md) for recorded design decisions (civil BS vs astronomy, ephemeris ports, auth, festivals, …).

## C4 structure

| Level | File |
|-------|------|
| C1 Context | [c1-context.puml](c1-context.puml) |
| C2 Containers | [c2-containers.puml](c2-containers.puml) |
| C3 API process | [c3-api-components.puml](c3-api-components.puml) — `internal/api` wiring + domain handlers (see DESIGN §10) |
| C3 Domain / ephemeris | [c3-domain-components.puml](c3-domain-components.puml) |
| C3 BS & festivals | [c3-bs-festivals.puml](c3-bs-festivals.puml) |

## Sequences

| Flow | File |
|------|------|
| Daily panchang (+ festivals) | [seq-daily-panchang.puml](seq-daily-panchang.puml) |
| Places search | [seq-places-search.puml](seq-places-search.puml) |
| Civil BS convert + offline adjust pipeline | [seq-bs-calendar.puml](seq-bs-calendar.puml) |

## Render

Open a `.puml` in an editor with PlantUML support, or:

```bash
plantuml docs/architecture/*.puml
```

C4 diagrams pull includes from the [C4-PlantUML](https://github.com/plantuml-stdlib/C4-PlantUML) GitHub raw URLs (network needed on first render unless you vendor the includes).
