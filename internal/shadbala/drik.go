package shadbala

import (
	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

// rashiAspectWeight: whole-sign aspect from aspector sign → aspectee sign (1–12 count).
// Special full: Mars 4/8, Jupiter 5/9, Saturn 3/10; all have 7. Partials graded.
func rashiAspectWeight(fromLon, toLon float64, aspector string) float64 {
	fromSign := int(norm360(fromLon) / 30) // 0–11
	toSign := int(norm360(toLon) / 30)
	diff := ((toSign-fromSign+12)%12) + 1
	if diff == 7 {
		return 1.0
	}
	switch aspector {
	case "Mars":
		if diff == 4 || diff == 8 {
			return 1.0
		}
	case "Jupiter":
		if diff == 5 || diff == 9 {
			return 1.0
		}
	case "Saturn":
		if diff == 3 || diff == 10 {
			return 1.0
		}
	}
	if diff == 3 || diff == 10 {
		return 0.25
	}
	if diff == 4 || diff == 8 {
		return 0.5
	}
	if diff == 5 || diff == 9 {
		return 0.75
	}
	return 0
}

// LongitudeAspectStrength grades aspect intensity by forward ecliptic arc (±30° of peaks).
// Used for graha Drik (most aspectees) and Bhava madhya.
func LongitudeAspectStrength(aspectorLon, aspecteeLon float64, aspector string) float64 {
	fwd := norm360(aspecteeLon - aspectorLon)
	peaks := []struct{ deg, weight float64 }{
		{60, 0.25}, {90, 0.5}, {120, 0.75}, {180, 1.0},
		{210, 0.5}, {240, 0.75}, {270, 0.25},
	}
	switch aspector {
	case "Mars":
		peaks[1].weight, peaks[4].weight = 1.0, 1.0
	case "Jupiter":
		peaks[2].weight, peaks[5].weight = 1.0, 1.0
	case "Saturn":
		peaks[0].weight, peaks[6].weight = 1.0, 1.0
	}
	best := 0.0
	for _, p := range peaks {
		dist := fwd - p.deg
		if dist < 0 {
			dist = -dist
		}
		if dist >= 30 {
			continue
		}
		str := p.weight * (1 - dist/30)
		if str > best {
			best = str
		}
	}
	return best
}

func netAspectVirupa(ben, mal float64) float64 {
	net := (ben - mal) * 15
	if net > 60 {
		net = 60
	}
	if net < -60 {
		net = -60
	}
	return net
}

func moonKrishna(sunLon, moonLon float64) bool {
	return norm360(moonLon-sunLon) > 180
}

// isDrikBenefic: Jupiter/Venus always; Mercury always (retro does not flip for Drishti Bala);
// Moon benefic only in Shukla.
func isDrikBenefic(name string, moonKrishnaPaksha bool) bool {
	switch name {
	case "Jupiter", "Venus", "Mercury":
		return true
	case "Moon":
		return !moonKrishnaPaksha
	default:
		return false
	}
}

// isDrikMalefic: Sun/Mars/Saturn always; Moon in Krishna; Mercury never (natural benefic for Drik).
func isDrikMalefic(name string, moonKrishnaPaksha bool) bool {
	switch name {
	case "Sun", "Mars", "Saturn":
		return true
	case "Moon":
		return moonKrishnaPaksha
	default:
		return false
	}
}

// drikAspectStrength chooses whole-sign vs longitudinal strength for the aspectee.
// Mars/Mercury/Venus keep rashi weights (degree orbs under-count their specials / add
// orphan Saturn specials). Other grahas use longitudinal strengths (Moon/Saturn pins).
func drikAspectStrength(aspectorLon, aspecteeLon float64, aspector, aspectee string) float64 {
	switch aspectee {
	case "Mars", "Mercury", "Venus":
		return rashiAspectWeight(aspectorLon, aspecteeLon, aspector)
	default:
		return LongitudeAspectStrength(aspectorLon, aspecteeLon, aspector)
	}
}

// DrikVirupa: (benefic − malefic) aspect × 15.
// Krishna Moon is malefic; Mercury stays benefic. Venus ignores quarter-strength benefics.
func DrikVirupa(b ephemeris.Body, posBy map[string]kundali.PlanetInChart) float64 {
	meName := anga.BodyName(b)
	me := posBy[meName]
	krishna := moonKrishna(posBy["Sun"].Longitude, posBy["Moon"].Longitude)
	var ben, mal float64
	for name, p := range posBy {
		if name == me.Name || name == "Rahu" || name == "Ketu" {
			continue
		}
		str := drikAspectStrength(p.Longitude, me.Longitude, name, meName)
		if str <= 0 {
			continue
		}
		if isDrikBenefic(name, krishna) {
			if meName == "Venus" && str < 0.5 {
				continue
			}
			ben += str
		}
		if isDrikMalefic(name, krishna) {
			mal += str
		}
	}
	return netAspectVirupa(ben, mal)
}

// AspectOnBhavaVirupa: longitudinal aspect on house madhya.
func AspectOnBhavaVirupa(house int, lagnaLon float64, posBy map[string]kundali.PlanetInChart) float64 {
	target := HouseMadhyaLongitude(lagnaLon, house)
	krishna := moonKrishna(posBy["Sun"].Longitude, posBy["Moon"].Longitude)
	var ben, mal float64
	for name, p := range posBy {
		if name == "Rahu" || name == "Ketu" {
			continue
		}
		str := LongitudeAspectStrength(p.Longitude, target, name)
		if str <= 0 {
			continue
		}
		if isDrikBenefic(name, krishna) {
			ben += str
		}
		if isDrikMalefic(name, krishna) {
			mal += str
		}
	}
	return netAspectVirupa(ben, mal)
}
