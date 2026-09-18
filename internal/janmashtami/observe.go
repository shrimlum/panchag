// Package janmashtami encodes Smarta and Vaishnava Krishna Janmashtami civil-day rules.
//
// Smarta: best Krishna Ashtami–Rohini combination at Nishita — Ashtami must cover
// Nishita; among Ashtami nights prefer Rohini (Jayanti); among bare Ashtami nights
// take the first (puurvaviddha). Vaishnava: Ashtami at sunrise, never Saptami.
package janmashtami

const (
	KrishnaSaptami  = 22
	KrishnaAshtami  = 23
	RohiniNakshatra = 4 // 1-based; Ashwini=1 … Rohini=4
)

// ObservesSmarta reports whether this civil day's Nishita owns Smarta Janmashtami.
//
// Pass angas from Nishita coverage (start and/or mid): Ashtami must be the tithi
// argument when Ashtami prevails anywhere in the Nishita window.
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

	// Jayanti yoga tonight.
	if todayRohini {
		if nextAshtami && nextRohini {
			return false // two Jayanti nights → last
		}
		return true
	}

	// Bare Ashtami: defer only to a later Jayanti (Ashtami+Rohini) night.
	if nextAshtami && nextRohini {
		return false
	}
	// Two bare Ashtami nights → first (puurvaviddha).
	if nextAshtami && !nextRohini {
		return true
	}
	if prevAshtami && !prevRohini {
		return false // second bare Ashtami
	}
	if prevAshtami && prevRohini {
		return false // prior Jayanti already observed
	}
	return true
}

// ObservesVaishnava reports Vaishnava / ISKCON-style civil day: Krishna Ashtami
// at sunrise — never a Saptami date.
func ObservesVaishnava(sunriseTithi int) bool {
	return sunriseTithi == KrishnaAshtami
}

// NishitaCover returns (tithi, nak) for Janmashtami: Ashtami if it prevails at
// Nishita start or midpoint; nakshatra from the Ashtami sample (prefer Rohini).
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
