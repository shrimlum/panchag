# Shadbala golden fixtures

| File | Purpose |
|------|---------|
| `formula_pins.json` | Pure formula expectations (Uccha, Kendradi, Naisargika, Natonnata plateau) |
| `drik_delhi_1990.json` | Full Drik Panchang Shadabala table for Delhi 1990-05-15 10:30 IST (Lahiri) |

Swiss tests: `internal/shadbala/swiss_test.go` (`cgo && swiss`).

## Tolerances (Delhi pin)

| Bala | Tol |
|------|-----|
| Sthana / Dig / Kala / Cheshta / Naisargika / Drik | ±5 virupa |
| Total pinda | ±20 virupa |

## Implementation notes

- **Kala:** noon-distance Natonnata; Gregorian Abda/Masa (Drik); unequal horas; Swiss equatorial declination; Sun Ayana double-scale; Moon Paksha doubled in Kala; Jupiter always Tribhaga.
- **Cheshta:** outer unreduced sheeghra; Mercury heliocentric−aphelion; Venus elongation; Sun \|decl\|/ε×60.
- **Drik:** Mercury stays benefic; Krishna Moon malefic; longitudinal aspects for most grahas; whole-sign for Mars/Mercury/Venus aspectees; Venus ignores quarter-strength benefics.
- **Sthana:** half-virupa Saptavargaja (22.5/15/7.5/3.75/1.875); Moon–Jupiter friend; Jupiter–Mercury neutral; male Drekkana never flips, female flips on even signs; dual-sign female 3rd drekkana.
