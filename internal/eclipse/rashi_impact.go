package eclipse

import (
	"github.com/shrimlum/panchang/internal/anga"
)

const schemeRashiImpact = "eclipse_rasi_nakshatra_v1"

// Impact tier for a birth moon sign relative to the eclipse.
type Impact string

const (
	ImpactBeneficial       Impact = "beneficial"
	ImpactNeutral          Impact = "neutral"
	ImpactChallenging      Impact = "challenging"
	ImpactHighlyActivated  Impact = "highly_activated"
)

// Relationship of birth moon sign to eclipse moon sign (whole-sign offset).
type Relationship string

const (
	RelSame         Relationship = "same"
	RelOpposite     Relationship = "opposite"
	RelTrine        Relationship = "trine"
	RelShadashtaka  Relationship = "shadashtaka"
	RelSecondTwelfth Relationship = "second_twelfth"
	RelOther        Relationship = "other"
)

// MoonNakshatra is the lunar mansion at eclipse peak.
type MoonNakshatra struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	Pada   int    `json:"pada,omitempty"`
	Lord   string `json:"lord,omitempty"`
}

// RashiImpactEntry is one birth moon sign's grahan impact.
type RashiImpactEntry struct {
	MoonSign     int          `json:"moon_sign"`
	Name         string       `json:"name"`
	NameEN       string       `json:"name_en,omitempty"`
	NameNE       string       `json:"name_ne,omitempty"`
	Impact       Impact       `json:"impact"`
	Relationship Relationship `json:"relationship"`
}

// RashiImpacts lists all 12 chandra/janma rashi impacts for an eclipse.
type RashiImpacts struct {
	Scheme                   string             `json:"scheme"`
	EclipseMoonSign          int                `json:"eclipse_moon_sign"`
	EclipseMoonNakshatra     int                `json:"eclipse_moon_nakshatra,omitempty"`
	EclipseSunSign           int                `json:"eclipse_sun_sign,omitempty"`
	BeneficialMoonSigns      []int              `json:"beneficial_moon_signs,omitempty"`
	ChallengingMoonSigns     []int              `json:"challenging_moon_signs,omitempty"`
	HighlyActivatedMoonSigns []int              `json:"highly_activated_moon_signs,omitempty"`
	Signs                    []RashiImpactEntry `json:"signs"`
}

// NakshatraAt returns a nakshatra snapshot from sidereal Moon longitude.
func NakshatraAt(moonLon float64) MoonNakshatra {
	_, n, _, _ := anga.FromLongitudes(0, moonLon)
	return MoonNakshatra{
		Number: n.Number,
		Name:   n.Name,
		Pada:   n.Pada,
		Lord:   n.Lord,
	}
}

// ComputeRashiImpacts derives whole-sign impacts from eclipse Moon rashi at peak.
func ComputeRashiImpacts(eclipseMoonSign, eclipseMoonNakshatra, eclipseSunSign int) RashiImpacts {
	out := RashiImpacts{
		Scheme:               schemeRashiImpact,
		EclipseMoonSign:      eclipseMoonSign,
		EclipseMoonNakshatra: eclipseMoonNakshatra,
		EclipseSunSign:       eclipseSunSign,
		Signs:                make([]RashiImpactEntry, 0, 12),
	}
	if eclipseMoonSign < 1 || eclipseMoonSign > 12 {
		return out
	}
	for b := 1; b <= 12; b++ {
		impact, rel := classifySignOffset((eclipseMoonSign-b+12)%12, eclipseMoonNakshatra, b)
		ms := MoonSignAt(float64(b-1)*30 + 15)
		entry := RashiImpactEntry{
			MoonSign:     b,
			Name:         ms.Name,
			NameEN:       ms.NameEN,
			NameNE:       ms.NameNE,
			Impact:       impact,
			Relationship: rel,
		}
		out.Signs = append(out.Signs, entry)
		switch impact {
		case ImpactBeneficial:
			out.BeneficialMoonSigns = append(out.BeneficialMoonSigns, b)
		case ImpactChallenging:
			out.ChallengingMoonSigns = append(out.ChallengingMoonSigns, b)
		case ImpactHighlyActivated:
			out.HighlyActivatedMoonSigns = append(out.HighlyActivatedMoonSigns, b)
		}
	}
	return out
}

func classifySignOffset(d, eclipseNakshatra, birthSign int) (Impact, Relationship) {
	_ = eclipseNakshatra
	_ = birthSign
	switch d {
	case 0:
		return ImpactHighlyActivated, RelSame
	case 6:
		return ImpactHighlyActivated, RelOpposite
	case 4, 8:
		return ImpactBeneficial, RelTrine
	case 5, 7:
		return ImpactChallenging, RelShadashtaka
	case 2, 10:
		return ImpactChallenging, RelSecondTwelfth
	default:
		return ImpactNeutral, RelOther
	}
}
