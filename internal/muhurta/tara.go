package muhurta

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/anga"
)

// Tara names in classical order (1–9) from janma nakshatra count.
var taraNames = [9]string{
	"Janma", "Sampat", "Vipat", "Kshema", "Pratyak", "Sadhya", "Naidhana", "Mitra", "Paramitra",
}

// Auspicious taras commonly accepted for general electional work.
var taraAuspicious = map[string]bool{
	"Sampat": true, "Kshema": true, "Sadhya": true, "Mitra": true, "Paramitra": true,
}

// TaraResult is tarabalam for transit Moon vs janma nakshatra.
type TaraResult struct {
	JanmaNakshatra   int    `json:"janma_nakshatra"`
	TransitNakshatra int    `json:"transit_nakshatra"`
	Number           int    `json:"number"` // 1–9
	Name             string `json:"name"`
	Auspicious       bool   `json:"auspicious"`
}

// ChandraBalamResult is Moon-sign strength vs janma rashi (1–12).
type ChandraBalamResult struct {
	JanmaRashi   int    `json:"janma_rashi"`
	TransitRashi int    `json:"transit_rashi"`
	Offset       int    `json:"offset"` // 0–11 from janma
	Auspicious   bool   `json:"auspicious"`
	Note         string `json:"note,omitempty"`
}

// Tarabalam: count from janma nakshatra (1–27) to transit (inclusive) mod 9.
// Formula: ((transit - janma + 27) % 27) % 9 + 1 → Janma…Paramitra.
func Tarabalam(janmaNak, transitNak int) (TaraResult, error) {
	if janmaNak < 1 || janmaNak > 27 || transitNak < 1 || transitNak > 27 {
		return TaraResult{}, fmt.Errorf("muhurta: nakshatra out of range")
	}
	idx := ((transitNak - janmaNak + 27) % 27) % 9
	name := taraNames[idx]
	return TaraResult{
		JanmaNakshatra:   janmaNak,
		TransitNakshatra: transitNak,
		Number:           idx + 1,
		Name:             name,
		Auspicious:       taraAuspicious[name],
	}, nil
}

// Chandrabalam: Moon in 1st, 3rd, 6th, 7th, 10th, 11th from janma Moon rashi is strong
// (common Nepali/North electional set; 0-based offset 0,2,5,6,9,10).
func Chandrabalam(janmaRashi, transitRashi int) (ChandraBalamResult, error) {
	if janmaRashi < 1 || janmaRashi > 12 || transitRashi < 1 || transitRashi > 12 {
		return ChandraBalamResult{}, fmt.Errorf("muhurta: rashi out of range")
	}
	off := (transitRashi - janmaRashi + 12) % 12
	ok := false
	switch off {
	case 0, 2, 5, 6, 9, 10:
		ok = true
	}
	note := ""
	if ok {
		note = "chandra balam present"
	} else {
		note = "chandra balam weak"
	}
	return ChandraBalamResult{
		JanmaRashi: janmaRashi, TransitRashi: transitRashi,
		Offset: off, Auspicious: ok, Note: note,
	}, nil
}

// NakshatraNumberFromLon returns 1–27 for a sidereal Moon longitude.
func NakshatraNumberFromLon(moonLon float64) int {
	_, nak, _, _ := anga.FromLongitudes(0, moonLon)
	return nak.Number
}

// RashiNumberFromLon returns 1–12 for a sidereal longitude.
func RashiNumberFromLon(lon float64) int {
	n, _ := anga.SignFromLongitude(lon)
	return n
}
