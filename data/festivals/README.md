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

Matching: sunrise (Udaya) by default; `निशीथः` samples Nishita midpoint; `अरुणोदयः` with `priority=vaishnava` uses Madhva/Drik Arunodaya (sunrise − 96 minutes) via [`internal/vaishnava`](../../internal/vaishnava). Relative rules use `anchor_festival_id` + `offset` (negative = day before). Lunar `month_number` follows classical **amanta** Chandramasa (1=Chaitra … 12=Phalguna), Drik-aligned. Nepali civic month names on Krishna/Amavasya days are often **purnimanta** (e.g. Kushe “Bhadra Aunsi” → amanta Shravana 5; Mata Tirtha “Baisakh Aunsi” → amanta Chaitra 1; Ghode Jatra “Chaitra Aunsi” → amanta Phalguna 12). Catalog includes common Nepali observances (Teej, Basanta Panchami, Swasthani Brata start/end, Sorha Shraddha / Pitru Paksha start–end on Bhadrapada Purnima→Amavasya, Dashain, **Tihar / Yamapanchak** five days, Chhath, Maghe/Saune/Baisakh sankrantis, Bishwakarma Puja on Kanya sankranti, etc.).

**Tihar / Yamapanchak (five days):** Engine months are **amanta**. Days 1–3 fall in **Ashwin** Krishna → Amavasya (purnimanta speech: Kartika); days 4–5 are **Kartika** Shukla Pratipada → Dwitiya. (1) Kaag Tihar — Krishna Trayodashi; (2) Kukur Tihar — Krishna Chaturdashi; (3) Gai Tihar + Laxmi Puja — Amavasya; (4) Goru Tihar / Govardhan / Mha Puja — Shukla Pratipada; (5) Bhai Tika — Shukla Dwitiya. India Diwali names share the same tithis where applicable.

**Ekadashi names:** Monthly rows `ekadashi-shukla` / `ekadashi-krishna` (and Vaishnava twins) keep stable IDs; the API `name` is the traditional amanta label for that lunar month (Kamada, Nirjala, Devutthana, Mokshada, Putrada, …). Adhika māsa uses Padmini / Parama.

**Ekadashi schools (parallel, never replace):** Smarta/Udaya IDs (`ekadashi-shukla`, `ekadashi-krishna`, …) stay as-is. Vaishnava twins (`*-vaishnava`) are separate rows tagged `Vaishnava`. `/v1/festivals` returns **both** when each school’s civil day matches (same day or adjacent when Viddha postpones). UI should display both labels.

**Somvar brata:** `saune-sombar` and `magh-sombar` use `anga_type=day` (Monday) with `solar_sidereal_month` 4 (Saun/Karka) and 10 (Magh/Makara). These are month-scoped Mondays only — not every Monday of the year.

**Still deferred:** Lhosar / ethnic calendars; Machhindranath and other Nepal Sambat–tied jatras; Gaura Parva; Bisket markers; civil BS/Gregorian state holidays; full multi-kaala school trees beyond monthly/named Vaishnava Ekadashi.

**AD↔BS** civil conversion is live (`/v1/calendar/ad-to-bs`, `bs-to-ad`); see [`../bs/README.md`](../bs/README.md). Festival civil days use Udaya / puurvaviddha (vriddhi → first day; **kshaya tithi → prior sunrise day** when the next sunrise skips the target) for Smarta rules; Vaishnava Ekadashi uses Arunodaya observance in parallel.

Legacy TOML under `lunar_month/tithi/{MM}/{DD}/{id}.toml` remains import-compatible.
