package electional

import "github.com/shrimlum/panchang/internal/electional/pitru"

// InPitruPaksha reports Krishna paksha of Bhadrapada (Pitru Paksha / Mahalaya).
func InPitruPaksha(snap DaySnapshot) bool {
	return pitru.InBhadrapadaKrishna(snap.LunarMonth, snap.Paksha)
}
