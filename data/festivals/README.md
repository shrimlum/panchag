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

Matching: sunrise (Udaya) by default; optional `kaala_fallbacks` (pipe-separated) tried in order when the preferred kaala misses. `निशीथः` samples Nishita midpoint (Shivaratri; Holika fallback); `प्रदोषः` shortly after sunset (Diwali/Lakshmi/Holika/Pradosha vrat/Yama Deepam) with **uttaraviddha** for Diwali/Laxmi when Pradosh Amavasya spans two evenings; `मध्याह्नः` midday (Ganesh/Basanta/Rama Navami); `अपराह्णः` 4th fifth of daytime (Vijayadashami); `अरुणोदयः` with `priority=vaishnava` uses Madhva/Drik Arunodaya (sunrise − 96 minutes) via [`internal/vaishnava`](../../internal/vaishnava). Kshaya tithi observance may use the **next sunrise lunar month** when the skipped tithi opens the new māsa (e.g. Ghatasthapana). Relative rules use `anchor_festival_id` + `offset` (negative = day before). Lunar `month_number` follows classical **amanta** Chandramasa (1=Chaitra … 12=Phalguna), Drik-aligned. Nepali civic month names on Krishna/Amavasya days are often **purnimanta** (e.g. Kushe “Bhadra Aunsi” → amanta Shravana 5; Mata Tirtha “Baisakh Aunsi” → amanta Chaitra 1; Ghode Jatra “Chaitra Aunsi” → amanta Phalguna 12). Catalog includes common Nepali observances (Teej, Basanta Panchami, Swasthani Brata start/end, Sorha Shraddha / Pitru Paksha start–end on Bhadrapada Purnima→Amavasya, Dashain, **Tihar / Yamapanchak** five days, Chhath, Maghe/Saune/Baisakh sankrantis, Bishwakarma Puja on Kanya sankranti, etc.).

**Cookbook (civil-day kaala):** Ekadashi → first Udaya, kshaya/Trisparsha on Dashami when the next sunrise is Dwadashi, or alpa-Gauna on Dashami when the next Udaya leftover dies within 2 muhurtas (Parana = next-morning Dwadashi muhurta); Rama Navami / Ganga Dussehra → Madhyahna (+Udaya fallback); Ganesh → Madhyahna; **Akshaya Tritiya → Madhyahna** (+Udaya; Tritiya-begin / Drik listing day); **Radha Ashtami → Madhyahna** (+Aparahna/Udaya); **Sharad Navaratri** begins Ashwin Shukla Pratipada (Udaya); Durga Ashtami / Mahanavami → Madhyahna (+Udaya); **Vijaya → Aparahna** Dashami; **Maha Shivaratri → Nishita** Krishna Chaturdashi (**uttaraviddha** if two Nishita nights); Holika → **holika_drik** (Pradosh Purnima with Bhadra-over / Punchha; never Mukha); **Nepal locations** also list **`holi-hills`** (Purnima-day colors) and **`holi-color`** (Terai / +1) together — hills on Holika day, plains one day later; `nepal_only` rows are filtered out outside Nepal; Diwali/Laxmi/Gai → Pradosh (+Nishita fallback); Dhanteras / Yama Deepam → Pradosh (+Udaya); Govardhan / Goru / Mha / Bhai → Madhyahna (+Udaya); monthly Pradosha → Pradosh; **Krishna Janmashtami Smarta → Nishita** best Ashtami–Rohini (`janmashtami_smarta`); **Vaishnava twin → Udaya** Ashtami never on Saptami (`janmashtami_vaishnava`); Sankashti → Udaya (moonrise Parana). Solar sankranti festivals ignore lunar `nija_only` / adhika gates.

**Sharad Navaratri / Dashain → Vijaya (Ashwin Shukla):** Not a fixed nine Gregorian dates — each day follows when that tithi is active locally (vriddhi may repeat a civil day; kshaya may skip a number; ritual structure stays Navadurga nine nights).

| Marker | Tithi | Civil-day rule | Muhurta note |
|--------|-------|----------------|--------------|
| `ghatasthapana` / `sharad-navaratri-pratipada` | Pratipada (Day 1) | **Udaya** Pratipada | Kalash in first ~⅓ of daytime after sunrise (Abhijit alt.); avoid Amavasya; Chitra/Vaidhriti filters deferred |
| Days 2–7 | Dwitiya…Saptami | Udaya (catalog markers where present, e.g. `fulpati` Saptami) | — |
| `maha-ashtami` (Durga Ashtami) | Ashtami (Day 8) | **Madhyahna** (+Udaya) | Kanya Puja Ashtami or Navami by custom |
| `maha-navami` | Navami (Day 9) | **Madhyahna** (+Udaya) | — |
| `vijayadashami` | Dashami | **Aparahna** (+short-tithi Udaya) | Ravana Dahan evening on that civil day |

Sequence: **Pratipada → nine-night Navaratri → Dashami at Aparahna → Vijaya Dashami**.

**Tihar / Yamapanchak (five days — not nakshatra Panchak):** Amanta months: days 1–3 = **Ashwin** Krishna Trayodashi → Amavasya (purnimanta speech: Kartika); days 4–5 = **Kartika** Shukla Pratipada → Dwitiya. Each day uses the tithi active in its observance window — not “five dates after Diwali.”

| Day | India / Nepal IDs | Tithi | Civil-day kaala |
|-----|-------------------|-------|-----------------|
| 1 | `dhanteras`, `yama-deepam`, `kaag-tihar` | Krishna Trayodashi | Evening **Pradosh** (Dhanteras / Yama Deepam); Kaag calendar often Udaya |
| 2 | `naraka-chaturdashi`, `kukur-tihar` | Krishna Chaturdashi | **Udaya** civil day; traditional abhyanga snana before sunrise that morning |
| 3 | `diwali`, `tihar-laxmi-puja`, `gai-tihar` | Amavasya | **Pradosh** (Amavasya after sunset); uttaraviddha + Nishita fallback |
| 4 | `govardhan-puja`, `goru-tihar`, `mha-puja` | Shukla Pratipada | **Madhyahna** daytime (+Udaya fallback) |
| 5 | `bhai-dooj`, `bhai-tika` | Shukla Dwitiya | **Madhyahna** daytime (+Udaya fallback) |

Same-day India/Nepal aliases are intentional. Vriddhi/kshaya or mismatched kaalas across the sequence can put two observances on one civil date or open a gap — that is regional timing, not a forced 5-day rewriter.

**Ekadashi names:** Monthly rows `ekadashi-shukla` / `ekadashi-krishna` (and Vaishnava twins) keep stable IDs; the API `name` is the traditional amanta label for that lunar month (Kamada, Nirjala, Devutthana, Mokshada, Putrada, …). Adhika māsa uses Padmini / Parama.

**Ekadashi schools (parallel, never replace):** Smarta IDs (`ekadashi-shukla`, `ekadashi-krishna`, …) use first Udaya, kshaya, and alpa-Gauna via [`internal/ekadashi`](../../internal/ekadashi). Vaishnava twins (`*-vaishnava`) use Arunodaya with **Athirikta → last day only** and **Paksha Vardhini → Mahadwadashi** (Dwadashi) when Purnima/Amavasya is vriddhi (Drik ISKCON list). `/v1/festivals` returns **both** when each school’s civil day matches (same day or adjacent when Viddha/Mahadwadashi postpones). UI should display both labels. Mahadwadashi type names (Trisparsha, Vanjuli, Unmilini, Jayanti, Pakshavardhini) are classified in [`internal/vaishnava`](../../internal/vaishnava) without changing the fast day.

**Janmashtami schools (parallel, never replace):** `krishna-janmashtami` (Smarta) prefers Nishita Ashtami–Rohini via [`internal/janmashtami`](../../internal/janmashtami). When Jayanti yoga exists but never meets Nishita, and Ashtami begins after a Saptami sunrise with Rohini only at the next Nishita, Smarta joins the Udaya Ashtami day (Drik “single date”). When Rohini begins only after Ashtami ends (Drik “without Rohini”), Smarta keeps the bare Ashtami Nishita night. `krishna-janmashtami-vaishnava` is Udaya Ashtami only (never Saptami; vriddhi → last sunrise). `/v1/festivals` emits both IDs.

**Holi (Nepal dual schools vs Drik Delhi school):** `holi-holika` uses `holika_drik` (Pradosh Purnima, Bhadra-over / Punchha). For **Nepal** locations the API also lists **`holi-hills`** (same civil day as Holika) and **`holi-color`** (+1 Terai) together. Drik’s Kathmandu pages follow the India/Delhi Holi school (no hills twin) — that listing difference is intentional; do not drop `holi-hills`. Outside Nepal, `nepal_only` rows (including hills) are filtered out.
**Somvar brata:** `saune-sombar` and `magh-sombar` use `anga_type=day` (Monday) with `solar_sidereal_month` 4 (Saun/Karka) and 10 (Magh/Makara). These are month-scoped Mondays only — not every Monday of the year.

**Still deferred:** Lhosar / ethnic calendars; Machhindranath and other Nepal Sambat–tied jatras; Gaura Parva; Bisket markers; civil BS/Gregorian state holidays; full multi-kaala school trees beyond monthly/named Vaishnava Ekadashi.

**AD↔BS** civil conversion is live (`/v1/calendar/ad-to-bs`, `bs-to-ad`); see [`../bs/README.md`](../bs/README.md). Festival civil days use Udaya / puurvaviddha (vriddhi → first day; **kshaya tithi → prior sunrise day** when the next sunrise skips the target) for Smarta rules; Vaishnava Ekadashi uses Arunodaya observance in parallel.

Legacy TOML under `lunar_month/tithi/{MM}/{DD}/{id}.toml` remains import-compatible.
