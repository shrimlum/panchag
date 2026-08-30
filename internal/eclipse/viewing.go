package eclipse

import (
	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/sankranti"
)

const SchemeDrikCommon = "drik_common"

// MoonSign is the sidereal Moon rashi at eclipse peak.
type MoonSign struct {
	Number int    `json:"number"`
	Name   string `json:"name"`              // Western English (compat)
	NameEN string `json:"name_en,omitempty"` // Sanskrit-style English
	NameNE string `json:"name_ne,omitempty"` // Devanagari
}

// Viewing is ritual/observational viewing guidance for the eclipse.
type Viewing struct {
	Scheme     string `json:"scheme"`
	Allowed    bool   `json:"allowed"`
	Favourable bool   `json:"favourable"`
	Note       string `json:"note,omitempty"`
	NoteNE     string `json:"note_ne,omitempty"`
}

// MoonSignAt maps sidereal ecliptic longitude to rashi 1–12.
func MoonSignAt(lon float64) MoonSign {
	n, name := anga.SignFromLongitude(lon)
	return MoonSign{
		Number: n,
		Name:   name,
		NameEN: sankranti.RashiNameEN(n),
		NameNE: sankranti.RashiNameNE(n),
	}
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
		v.NoteNE = "सूर्यग्रहण सिधै नहेर्नुहोस्"
		return v
	}
	v.Allowed = true
	if hasLoc {
		v.Favourable = visible
		if visible {
			v.Note = "lunar eclipse darshan permitted when visible"
			v.NoteNE = "चन्द्रग्रहण देखिने स्थानमा दर्शन गर्न सकिन्छ"
		} else {
			v.Note = "lunar eclipse not visible at location"
			v.NoteNE = "यस स्थानबाट चन्द्रग्रहण देखिँदैन"
		}
		return v
	}
	v.Favourable = true
	v.Note = "lunar eclipse darshan permitted"
	v.NoteNE = "चन्द्रग्रहण दर्शन गर्न सकिन्छ"
	return v
}
