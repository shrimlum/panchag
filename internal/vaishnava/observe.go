package vaishnava

// ShuklaEkadashi and KrishnaEkadashi are 1–30 tithi numbers.
const (
	ShuklaEkadashi  = 11
	KrishnaEkadashi = 26
)

// ObservesEkadashi reports whether this civil day is the Vaishnava fast day
// for target tithi 11 (Shukla) or 26 (Krishna), using Arunodaya tithi samples.
//
// Rules (Madhva / Drik ISKCON list):
//   - Sampurna: Ekadashi at today's Arunodaya, and not also tomorrow → observe today.
//   - Athirikta: Ekadashi at consecutive Arunodayas → observe the last day only
//     (matches Drik ISKCON / Hamro Vaishnava twin; nextArunodayaTithi==0 skips this gate).
//   - Paksha Vardhini Mahadwadashi: when the same paksha's Purnima (Shukla) or
//     Amavasya (Krishna) spans two sunrises, abandon Shuddha Ekadashi and fast on
//     Dwadashi instead (Drik ISKCON; see PakshaVardhini).
//   - Viddha: Dashami at previous Arunodaya and Dwadashi today → observe today
//     (Dashami-contaminated Ekadashi is skipped).
//   - Kshaya: Ekadashi never at Arunodaya; Dwadashi today after Dashami yesterday → observe today.
func ObservesEkadashi(target, prevArunodayaTithi, todayArunodayaTithi, nextArunodayaTithi int, pakshaVardhini bool) bool {
	if target != ShuklaEkadashi && target != KrishnaEkadashi {
		return false
	}
	dashami := target - 1
	dwadashi := target + 1

	if todayArunodayaTithi == target {
		// Athirikta: prefer the last Arunodaya-Ekadashi civil day (ISKCON list).
		if nextArunodayaTithi == target {
			return false
		}
		if pakshaVardhini {
			return false // Shuddha Ekadashi abandoned for Mahadwadashi
		}
		return true // sampurna / athirikta last day
	}
	if todayArunodayaTithi != dwadashi {
		return false
	}
	// Mahadwadashi after abandoned Shuddha Ekadashi.
	if pakshaVardhini && prevArunodayaTithi == target {
		return true
	}
	// Fast postponed onto Dwadashi civil day.
	if prevArunodayaTithi == dashami {
		return true // viddha or kshaya after Dashami at Arunodaya
	}
	if prevArunodayaTithi != target && prevArunodayaTithi != dwadashi {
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
	return prev >= 16 && prev < dashami
}

// PakshaVardhini reports whether the paksha ending tithi is vriddhi (two sunrises).
// sunriseFromToday is sunrise tithi numbers starting at the candidate fast day,
// looking forward through the rest of the paksha (typically ≤8 civil days).
//
// shukla=true → Purnima (15); shukla=false → Amavasya (30).
func PakshaVardhini(shukla bool, sunriseFromToday []int) bool {
	endTithi := 30
	if shukla {
		endTithi = 15
	}
	for i := 0; i+1 < len(sunriseFromToday); i++ {
		a, b := sunriseFromToday[i], sunriseFromToday[i+1]
		if a == endTithi && b == endTithi {
			return true
		}
		if shukla {
			if a >= 16 {
				return false
			}
		} else if a >= 1 && a <= 15 {
			return false
		}
	}
	return false
}
