package eclipse

import "github.com/shrimlum/panchang/internal/anga"

// MoonSign is the sidereal Moon rashi at eclipse peak.
type MoonSign struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

// Viewing is ritual/observational viewing guidance for the eclipse.
type Viewing struct {
	Scheme     string `json:"scheme"`
	Allowed    bool   `json:"allowed"`
	Favourable bool   `json:"favourable"`
	Note       string `json:"note,omitempty"`
}

// MoonSignAt maps sidereal ecliptic longitude to rashi 1–12.
func MoonSignAt(lon float64) MoonSign {
	n, name := anga.SignFromLongitude(lon)
	return MoonSign{Number: n, Name: name}
}

// ComputeViewing returns drik_common viewing flags.
// Solar: never view. Lunar: allowed; favourable when visible if location known,
// otherwise favourable.
func ComputeViewing(kind Kind, hasLoc, visible bool) Viewing {
	v := Viewing{Scheme: SchemeDrikCommon}
	if kind == KindSolar {
		v.Allowed = false
		v.Favourable = false
		v.Note = "do not view solar eclipse directly"
		return v
	}
	v.Allowed = true
	if hasLoc {
		v.Favourable = visible
		if visible {
			v.Note = "lunar eclipse darshan permitted when visible"
		} else {
			v.Note = "lunar eclipse not visible at location"
		}
		return v
	}
	v.Favourable = true
	v.Note = "lunar eclipse darshan permitted"
	return v
}
