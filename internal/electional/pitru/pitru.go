// Package pitru detects Pitru Paksha (Mahalaya) calendar gates.
package pitru

const bhadrapadaLunarMonth = 6

// InBhadrapadaKrishna reports Krishna paksha of Bhadrapada (Pitru Paksha / Mahalaya).
func InBhadrapadaKrishna(lunarMonth int, paksha string) bool {
	if lunarMonth != bhadrapadaLunarMonth {
		return false
	}
	return paksha == "Krishna"
}
