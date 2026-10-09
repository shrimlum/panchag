// Package janmashtami: Smarta (Nishita Ashtami–Rohini) and Vaishnava (Udaya Ashtami) rules.
package janmashtami

const (
	KrishnaSaptami  = 22
	KrishnaAshtami  = 23
	RohiniNakshatra = 4 // 1-based; Ashwini=1 … Rohini=4
)

// ObservesSmarta reports whether this Nishita owns Smarta Janmashtami.
// tithi/nak should reflect Ashtami coverage anywhere in the Nishita window.
func ObservesSmarta(nishitaTithi, nishitaNak, prevNishitaTithi, prevNishitaNak, nextNishitaTithi, nextNishitaNak int) bool {
	todayAshtami := nishitaTithi == KrishnaAshtami
	todayRohini := nishitaNak == RohiniNakshatra
	nextAshtami := nextNishitaTithi == KrishnaAshtami
	nextRohini := nextNishitaNak == RohiniNakshatra
	prevAshtami := prevNishitaTithi == KrishnaAshtami
	prevRohini := prevNishitaNak == RohiniNakshatra

	if !todayAshtami {
		return false
	}

	if !todayRohini {
		if nextAshtami && nextRohini {
			return false
		}
		if nextAshtami && !nextRohini {
			return true
		}
		if prevAshtami && !prevRohini {
			return false
		}
		if prevAshtami && prevRohini {
			return false
		}
		return true
	}
	if nextAshtami && nextRohini {
		return false
	}
	return true
}

// JayantiYogaAt is true when any (tithi,nak) sample pair is Ashtami+Rohini.
// Pass flat pairs: t1,n1,t2,n2,...
func JayantiYogaAt(tithiNakPairs ...int) bool {
	for i := 0; i+1 < len(tithiNakPairs); i += 2 {
		if tithiNakPairs[i] == KrishnaAshtami && tithiNakPairs[i+1] == RohiniNakshatra {
			return true
		}
	}
	return false
}

// ShouldDeferBareAshtamiNishita is true when Ashtami starts after today's sunrise
// (Saptami civil day), tonight's Nishita is bare Ashtami, tomorrow's sunrise is
// Ashtami with Rohini-only at the next Nishita, and Jayanti yoga still occurs
// somewhere on the Ashtami day (misses every Nishita). Drik then lists a single
// Udaya-Ashtami date (e.g. 2027). When Rohini begins only after Ashtami ends
// ("Janmashtami without Rohini"), keep the bare Ashtami Nishita night instead
// (e.g. CHI 2017/2022/2025).
func ShouldDeferBareAshtamiNishita(sunriseTithi, nextSunriseTithi, nishitaTithi, nishitaNak, nextNishitaTithi, nextNishitaNak int, jayantiExists bool) bool {
	if !jayantiExists {
		return false
	}
	if nishitaTithi != KrishnaAshtami || nishitaNak == RohiniNakshatra {
		return false
	}
	if sunriseTithi == KrishnaAshtami {
		return false
	}
	if nextSunriseTithi != KrishnaAshtami {
		return false
	}
	if nextNishitaTithi == KrishnaAshtami {
		return false
	}
	return nextNishitaNak == RohiniNakshatra
}

// ObservesSmartaUdayaJoin takes the Udaya Ashtami civil day only when the prior
// night's bare Ashtami Nishita was deferred via ShouldDeferBareAshtamiNishita
// (Drik 2027 single date). KTM/CHI 2028 keep Smarta on the bare-Ashtami night and
// must not also join the next sunrise. jayantiExists is sampled on the Udaya day.
func ObservesSmartaUdayaJoin(sunriseTithi, prevSunriseTithi, prevNishitaTithi, prevNishitaNak, nishitaTithi, nishitaNak int, jayantiExists bool) bool {
	if sunriseTithi != KrishnaAshtami {
		return false
	}
	return ShouldDeferBareAshtamiNishita(prevSunriseTithi, sunriseTithi, prevNishitaTithi, prevNishitaNak, nishitaTithi, nishitaNak, jayantiExists)
}

// ObservesVaishnava is true when sunrise is Krishna Ashtami (never Saptami).
func ObservesVaishnava(sunriseTithi int) bool {
	return sunriseTithi == KrishnaAshtami
}

// NishitaCover picks Ashtami if it prevails at start or mid; prefers Rohini nak.
func NishitaCover(startTithi, startNak, midTithi, midNak int) (tithi, nak int) {
	startAsh := startTithi == KrishnaAshtami
	midAsh := midTithi == KrishnaAshtami
	if !startAsh && !midAsh {
		return startTithi, startNak
	}
	if startAsh && startNak == RohiniNakshatra {
		return KrishnaAshtami, RohiniNakshatra
	}
	if midAsh && midNak == RohiniNakshatra {
		return KrishnaAshtami, RohiniNakshatra
	}
	if startAsh {
		return KrishnaAshtami, startNak
	}
	return KrishnaAshtami, midNak
}
