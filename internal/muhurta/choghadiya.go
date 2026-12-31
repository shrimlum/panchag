package muhurta

import "time"

// ChoghadiyaKind is one of the seven choghadiya qualities.
type ChoghadiyaKind string

const (
	ChoghadiyaUdveg ChoghadiyaKind = "Udveg"
	ChoghadiyaChal  ChoghadiyaKind = "Chal"
	ChoghadiyaLabh  ChoghadiyaKind = "Labh"
	ChoghadiyaAmrit ChoghadiyaKind = "Amrit"
	ChoghadiyaKaal  ChoghadiyaKind = "Kaal"
	ChoghadiyaShubh ChoghadiyaKind = "Shubh"
	ChoghadiyaRog   ChoghadiyaKind = "Rog"
)

// ChoghadiyaSlot is one of eight day or night segments.
type ChoghadiyaSlot struct {
	Name         string         `json:"name"`
	Kind         ChoghadiyaKind `json:"kind"`
	Start        time.Time      `json:"start_time"`
	End          time.Time      `json:"end_time"`
	StartLocal   string         `json:"start_local,omitempty"`
	EndLocal     string         `json:"end_local,omitempty"`
	Daytime      bool           `json:"daytime"`
	Inauspicious bool           `json:"inauspicious"`
	Auspicious   bool           `json:"auspicious"`
	VaarVela     bool           `json:"vaar_vela,omitempty"`
	KaalVela     bool           `json:"kaal_vela,omitempty"`
	KaalRatri    bool           `json:"kaal_ratri,omitempty"`
}

var dayChoghadiyaSeq = map[time.Weekday][8]ChoghadiyaKind{
	time.Sunday:    {ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg},
	time.Monday:    {ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit},
	time.Tuesday:   {ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog},
	time.Wednesday: {ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh},
	time.Thursday:  {ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh},
	time.Friday:    {ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal},
	time.Saturday:  {ChoghadiyaKaal, ChoghadiyaShubh, ChoghadiyaRog, ChoghadiyaUdveg, ChoghadiyaChal, ChoghadiyaLabh, ChoghadiyaAmrit, ChoghadiyaKaal},
}

var nightChoghadiyaSeq = map[time.Weekday][8]ChoghadiyaKind{
	time.Sunday:    {ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh},
	time.Monday:    {ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal},
	time.Tuesday:   {ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal},
	time.Wednesday: {ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg},
	time.Thursday:  {ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit},
	time.Friday:    {ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog},
	time.Saturday:  {ChoghadiyaLabh, ChoghadiyaUdveg, ChoghadiyaShubh, ChoghadiyaAmrit, ChoghadiyaChal, ChoghadiyaRog, ChoghadiyaKaal, ChoghadiyaLabh},
}

func choghadiyaFlags(k ChoghadiyaKind) (auspicious, inauspicious bool) {
	switch k {
	case ChoghadiyaAmrit, ChoghadiyaShubh, ChoghadiyaLabh:
		return true, false
	case ChoghadiyaUdveg, ChoghadiyaKaal, ChoghadiyaRog:
		return false, true
	default:
		return false, false // Chal — neutral
	}
}

// Choghadiya returns 8 daytime + 8 nighttime slots for the given sunrise day.
func Choghadiya(sunrise, sunset, nextSunrise time.Time, weekday time.Weekday) []ChoghadiyaSlot {
	dayParts := DayParts(sunrise, sunset, 8)
	nightParts := DayParts(sunset, nextSunrise, 8)
	out := make([]ChoghadiyaSlot, 0, 16)
	daySeq := dayChoghadiyaSeq[weekday]
	for i, iv := range dayParts {
		k := daySeq[i]
		aus, inaus := choghadiyaFlags(k)
		slot := ChoghadiyaSlot{
			Name: string(k), Kind: k, Start: iv.Start, End: iv.End,
			Daytime: true, Auspicious: aus, Inauspicious: inaus,
			KaalVela: i == 6, VaarVela: i == 7,
		}
		out = append(out, slot)
	}
	nightSeq := nightChoghadiyaSeq[weekday]
	for i, iv := range nightParts {
		k := nightSeq[i]
		aus, inaus := choghadiyaFlags(k)
		out = append(out, ChoghadiyaSlot{
			Name: string(k), Kind: k, Start: iv.Start, End: iv.End,
			Daytime: false, Auspicious: aus, Inauspicious: inaus,
			KaalRatri: i == 4,
		})
	}
	return out
}
