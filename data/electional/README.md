# Electional purpose rules

[`purposes.tsv`](purposes.tsv) drives `GET /v1/muhurta/for`, `GET /v1/muhurta/month`, and `GET /v1/muhurta/purposes`.

**19 purposes** remain — events with real calendar rules or Tier F flexible daily rules. Generic intraday timing also uses **`GET /v1/muhurta/daily`** (`highlights.good_windows`).

## Choghadiya columns (existing)

Prefer Choghadiya kinds, forbid core names, vela/ganda/vinchudo flags, Panchaka Rahita requirement, boost windows, preferred hora lords / lagna signs, optional auspicious-Tara requirement.

## Gate columns (optional trailing)

| Column | Meaning |
|--------|---------|
| `tags` | Optional metadata |
| `required_anchor` | `birth_date` when life-day gate applies |
| `allowed_life_days` | Pipe-separated life days (birth day = day 1) |
| `forbid_lunar_months` | Amanta month numbers 1–12 |
| `forbid_tithis` | Tithi numbers 1–30 |
| `forbid_adhika` | Reject Adhika masa |
| `forbid_panchak` | Reject Panchak day flag |
| `category` | `major` (all current purposes) |
| `ui_mode` | `year_calendar`, `sanskara_day`, `daily`, or `vrat` |
| `drik_ref` | Drik page slug for validation docs |
| `forbid_chaturmas` | Reject Devshayani→Devutthani Ekadashi range |
| `forbid_shukra_combust` | Reject when Venus within 10° of Sun at sunrise |
| `forbid_guru_combust` | Reject when Jupiter within 11° of Sun at sunrise |
| `min_window_minutes` | Drop scored windows shorter than this (48 for rituals) |
| `max_start_hour` | Drop windows starting at or after this local hour (21 for vehicle) |
| `allow_weekdays` | Allow-list weekday ints (0=Sun … 6=Sat) |
| `allow_tithis` / `allow_nakshatras` | Sanskara allow-lists |
| `forbid_lagna_signs` | Drop windows whose lagna sign matches (e.g. Aries\|Scorpio\|Pisces) |
| `forbid_pitru_paksha` | Reject Krishna paksha of Bhadrapada (Pitru Paksha) |
| `forbid_eclipse_sutak` | Reject civil days overlapping eclipse Sutak (BS-year prefetch) |
| `forbid_weekdays` | Forbid weekday ints (0=Sun … 6=Sat) at sunrise |
| `forbid_nakshatras` | Forbid nakshatra numbers 1–27 at sunrise |
| `forbid_window_nakshatras` | Forbid nakshatra at window start (ephemeris sample) |
| `forbid_yoga_quality` | Forbid sunrise/window yoga quality (e.g. `inauspicious`) |
| `forbid_karanas` | Forbid karana names at sunrise/window (e.g. `Vishti`) |
| `forbid_combust_at_window` | Forbid Guru/Shukra combust at window start (`Shukra\|Guru`) |
| `boost_weekdays` | Score boost when civil weekday matches (0=Sun … 6=Sat); does not reject days |
| `boost_tithis` | Score boost when sunrise tithi matches; does not reject days |
| `boost_nakshatras` | Score boost when sunrise nakshatra matches; does not reject days |

## Purpose tiers (v2, Drik/Nepal-aligned)

| Tier | Purposes | Day gates | Window gates |
|------|----------|-----------|--------------|
| **A — Vivah** | `marriage` | Months, tithis, adhika, panchak, Chaturmas, combust, Pitru Paksha, eclipse Sutak, weekday forbid, sunrise yoga/karana/nakshatra | Vishti, inauspicious yoga, forbidden nakshatra, lagna, Guru/Shukra combust |
| **B — Griha** | `griha_pravesh` | Chaturmas, combust, Pitru Paksha, eclipse Sutak, adhika, panchak, tithi forbid | Same window gates as A (no weekday/nakshatra sunrise table) |
| **C — Purchase** | `buy_home`, `buy_vehicle` | Pitru Paksha, eclipse Sutak, tithi forbid; `buy_home` also panchak | Vishti karana + inauspicious yoga at window start |
| **D — Sanskara** | `engagement`, `annaprashan`, `namkaran`, `mundan` | Engagement: month/tithi/adhika + Pitru/eclipse; sanskara: allow-lists and/or life-day + Pitru/eclipse/adhika | Lagna forbid (where set), Vishti, inauspicious yoga |
| **E — Ritual** | `start_pooja`, `shiva_pooja`, `hom_havan`, `satya_narayan_pooja`, `diksha`, `mantra_initiation` | Pitru Paksha, eclipse Sutak, Amavasya/Chaturdashi tithi forbid | Vishti, inauspicious yoga; 48 min minimum; optional calendar boosts |
| **F — Flexible daily** | `application_submit`, `business_start`, `business_meeting`, `new_job`, `contract_signing` | Pitru Paksha, eclipse Sutak, tithi 14/29/30 forbid | Vishti/yoga window gates; **boost** (not gate) on favorable weekday/tithi/nakshatra via `boost_*` columns |

## Daily good windows (no purpose ID)

`GET /v1/muhurta/daily` computes `highlights.good_windows` via `internal/muhurta/recommend.go`: prefer Amrit/Shubh/Labh, subtract Rahu Kalam/Yamaganda/Gulika/Dur Muhurtam and velas, boost Abhijit and allied core windows. Same scoring engine backs `/v1/muhurta/for`.

Eclipse lookup uses **one `Find` per Bikram Sambat year** (Baisakh 1 → Chaitra end), cached in-process and reused across month/day scans.

## Marriage / engagement

Common North-India / Nepal practice (not exhaustive shastra):

- **Forbidden lunar months:** Ashadha (4), Pausha (10), Magha (11)
- **Marriage forbidden tithis:** Chaturthi, Navami, Chaturdashi, Amavasya variants (4, 9, 14, 19, 24, 29, 30)
- **Engagement:** same months + adhika; lighter tithi forbid (14, 29, 30)
- **Marriage only:** also reject Adhika masa and Panchak days
- **Marriage / griha pravesh:** Chaturmas (Ashadha Shukla 11 → Kartik Shukla 11 at sunrise), Shukra/Guru combust at sunrise

## Namkaran (Nepali Nwaran)

- Traditionally on **life day 11**; **life day 12** is also widely accepted.
- **Birth civil date = life day 1** in the request location timezone.
- Example: birth `2026-08-01` → eligible naming dates `2026-08-11` and `2026-08-12`.

## Window duration

- Year-calendar pages use a **5 minute** minimum (Drik parity).
- Major rituals use **48 minutes** (2 ghati) so windows are usable for mantra japa.

## Verification

Underlying clocks/flags via Drik goldens under `testdata/drik/`; gate and scoring logic via unit tests in `internal/electional` and `internal/muhurta`.
