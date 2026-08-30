package electional

const bhadrapadaLunarMonth = 6

// InPitruPaksha reports Krishna paksha of Bhadrapada (Pitru Paksha / Mahalaya).
func InPitruPaksha(snap DaySnapshot) bool {
	if snap.LunarMonth != bhadrapadaLunarMonth {
		return false
	}
	return snap.Paksha == "Krishna"
}
