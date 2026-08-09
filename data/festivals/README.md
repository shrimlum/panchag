# Festival rules

Flat catalog (preferred):

- [`festivals.tsv`](festivals.tsv) — tab-separated source of truth (~70 curated rules, Nepal-focused + common North Indian)
- [`festivals.db`](festivals.db) — SQLite dump of the same rows

Regenerate SQLite from TSV:

```bash
go run ./cmd/festivals-dump -in data/festivals/festivals.tsv -tsv '' -db data/festivals/festivals.db
```

Merge supported [adyatithi](https://github.com/jyotisham/adyatithi) TOML (lunar tithi/nakshatra/yoga, sunrise/nishita kaala only; existing ids kept):

```bash
go run ./cmd/festivals-import-adyatithi -adyatithi /path/to/adyatithi
```

API load order under `FESTIVAL_RULES_DIR` (default `data/festivals`):
`festivals.tsv` → `festivals.db` → recursive `*.toml`. Override with `FESTIVAL_RULES=/path/to/file`.

Matching: sunrise (Udaya) by default; `निशीथः` samples Nishita midpoint; relative rules use `anchor_festival_id` + `offset` (negative = day before). Lunar `month_number` follows classical **amanta** Chandramasa (1=Chaitra … 12=Phalguna), Drik-aligned. Catalog includes common Nepali observances (Teej, Basanta Panchami, Swasthani Brata start/end, Dashain/Tihar names, Chhath, Maghe/Saune/Baisakh sankrantis, etc.).

**AD↔BS** civil conversion is live (`/v1/calendar/ad-to-bs`, `bs-to-ad`); see [`../bs/README.md`](../bs/README.md). Festival civil days use Udaya / puurvaviddha (vriddhi → first day). Still deferred: Lhosar / ethnic calendars, Smarta–Vaishnava multi-kaala school trees.

Legacy TOML under `lunar_month/tithi/{MM}/{DD}/{id}.toml` remains import-compatible.
