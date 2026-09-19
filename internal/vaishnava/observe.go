package vaishnava

const (
	ShuklaEkadashi  = 11
	KrishnaEkadashi = 26
)

// ObservesEkadashi reports the Vaishnava fast day for tithi 11/26 from Arunodaya samples.
// Athirikta → last day only; Paksha Vardhini → Dwadashi instead of Shuddha Ekadashi;
// Viddha/kshaya may postpone onto Dwadashi.
func ObservesEkadashi(target, prevArunodayaTithi, todayArunodayaTithi, nextArunodayaTithi int, pakshaVardhini bool) bool {
	if target != ShuklaEkadashi && target != KrishnaEkadashi {
		return false
	}
	dashami := target - 1
	dwadashi := target + 1

	if todayArunodayaTithi == target {
		if nextArunodayaTithi == target {
			return false
		}
		if pakshaVardhini {
			return false
		}
		return true
	}
	if todayArunodayaTithi != dwadashi {
		return false
	}
	if pakshaVardhini && prevArunodayaTithi == target {
		return true
	}
	if prevArunodayaTithi == dashami {
		return true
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

// PakshaVardhini is true when Purnima (shukla) or Amavasya (krishna) spans two
// consecutive sunrises in sunriseFromToday (today forward through the paksha).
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
