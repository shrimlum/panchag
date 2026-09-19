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
