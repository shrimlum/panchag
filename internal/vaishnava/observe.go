package vaishnava

// ShuklaEkadashi and KrishnaEkadashi are 1–30 tithi numbers.
const (
	ShuklaEkadashi  = 11
	KrishnaEkadashi = 26
)

// ObservesEkadashi reports whether this civil day is the Vaishnava fast day
// for target tithi 11 (Shukla) or 26 (Krishna), using Arunodaya tithi samples.
//
// Rules (Madhva / Drik-class):
//   - Sampurna: Ekadashi at today's Arunodaya → observe today.
//   - Athirikta: Ekadashi at consecutive Arunodayas → observe both days.
//   - Viddha: Dashami at previous Arunodaya and Dwadashi today → observe today
//     (Dashami-contaminated Ekadashi is skipped).
//   - Kshaya: Ekadashi never at Arunodaya; Dwadashi today after Dashami yesterday → observe today.
func ObservesEkadashi(target, prevArunodayaTithi, todayArunodayaTithi int) bool {
	if target != ShuklaEkadashi && target != KrishnaEkadashi {
		return false
	}
	dashami := target - 1
	dwadashi := target + 1

	if todayArunodayaTithi == target {
		return true // sampurna / athirikta continuation
	}
	if todayArunodayaTithi != dwadashi {
		return false
	}
	// Fast postponed onto Dwadashi civil day.
	if prevArunodayaTithi == dashami {
		return true // viddha or kshaya after Dashami at Arunodaya
	}
	if prevArunodayaTithi != target && prevArunodayaTithi != dwadashi {
		// Kshaya: jumped past Ekadashi (e.g. Navami/Dashami earlier → Dwadashi today
		// without Ekadashi at either Arunodaya). Allow when prev is before Dashami
		// in the same paksha (prev < dashami for shukla, or between 15 and dashami for krishna).
		return tithiBeforeDashami(prevArunodayaTithi, dashami, target)
	}
	return false
}

func tithiBeforeDashami(prev, dashami, target int) bool {
	if prev <= 0 {
		return false
	}
	if target == ShuklaEkadashi {
		return prev > 0 && prev < dashami
	}
	// Krishna: Dashami is 25; earlier dark-fortnight tithis are 16–24.
	return prev >= 16 && prev < dashami
}
