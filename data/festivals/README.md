# Festival rules

Flat catalog (preferred):

- [`festivals.tsv`](festivals.tsv) — tab-separated source of truth (~85 curated rules, Nepal-focused + common North Indian)

Regenerate / normalize TSV:

```bash
go run ./cmd/festivals-dump -in data/festivals/festivals.tsv -tsv data/festivals/festivals.tsv
```

Merge supported [adyatithi](https://github.com/jyotisham/adyatithi) TOML (lunar tithi/nakshatra/yoga, sunrise/nishita kaala only; existing ids kept):

```bash
go run ./cmd/festivals-import-adyatithi -adyatithi /path/to/adyatithi
```

API load: `FESTIVAL_RULES` file or `FESTIVAL_RULES_DIR` (default `data/festivals`) → **`festivals.tsv` only**. TOML trees are for import tools (`festivals-import-adyatithi` / `festivals-dump -in <dir>`).

Matching: sunrise (Udaya) by default; `निशीथः` samples Nishita midpoint; relative rules use `anchor_festival_id` + `offset` (negative = day before). Lunar `month_number` follows classical **amanta** Chandramasa (1=Chaitra … 12=Phalguna), Drik-aligned. Catalog includes common Nepali observances (Teej, Basanta Panchami, Swasthani Brata start/end, Dashain/Tihar names, Chhath, Maghe/Saune/Baisakh sankrantis, etc.).

**Somvar brata:** `saune-sombar` and `magh-sombar` use `anga_type=day` (Monday) with `solar_sidereal_month` 4 (Saun/Karka) and 10 (Magh/Makara). These are month-scoped Mondays only — not every Monday of the year.

**Still deferred:** Lhosar / ethnic calendars; Machhindranath and other Nepal Sambat–tied jatras; Gaura Parva; Bisket markers; civil BS/Gregorian state holidays; Smarta–Vaishnava multi-kaala school trees.

**AD↔BS** civil conversion is live (`/v1/calendar/ad-to-bs`, `bs-to-ad`); see [`../bs/README.md`](../bs/README.md). Festival civil days use Udaya / puurvaviddha (vriddhi → first day).

Legacy TOML under `lunar_month/tithi/{MM}/{DD}/{id}.toml` remains import-compatible.
