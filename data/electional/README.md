# Electional purpose rules

[`purposes.tsv`](purposes.tsv) drives `GET /v1/muhurta/for` and `GET /v1/muhurta/purposes`.

## Choghadiya columns (existing)

Prefer Choghadiya kinds, forbid core names, vela/ganda/vinchudo flags, Panchaka Rahita requirement, boost windows, preferred hora lords / lagna signs, optional auspicious-Tara requirement.

## Gate columns (optional trailing)

| Column | Meaning |
|--------|---------|
| `tags` | Metadata (`cultural_optional` for elective medical) |
| `required_anchor` | `birth_date` when life-day gate applies |
| `allowed_life_days` | Pipe-separated life days (birth day = day 1) |
| `forbid_lunar_months` | Amanta month numbers 1–12 |
| `forbid_tithis` | Tithi numbers 1–30 |
| `forbid_adhika` | Reject Adhika masa |
| `forbid_panchak` | Reject Panchak day flag |

## Marriage / engagement (v1 table)

Common North-India / Nepal practice (not exhaustive shastra):

- **Forbidden lunar months:** Ashadha (4), Pausha (10), Magha (11)
- **Marriage forbidden tithis:** Chaturthi, Navami, Chaturdashi, Amavasya variants (4, 9, 14, 19, 24, 29, 30)
- **Engagement:** same months + adhika; lighter tithi forbid (14, 29, 30)
- **Marriage only:** also reject Adhika masa and Panchak days

Chaturmas as a continuous date-range gate is deferred.

## Namkaran (Nepali Nwaran)

- Traditionally on **life day 11**; **life day 12** is also widely accepted.
- **Birth civil date = life day 1** in the request location timezone.
- Example: birth `2026-08-01` → eligible naming dates `2026-08-11` and `2026-08-12`.
- Fallback days (21st, 41st) and gender-specific variants are documented only; not gated in v1.

## Verification

Underlying clocks/flags via Drik goldens under `testdata/drik/`; gate and scoring logic via unit tests in `internal/electional`.
