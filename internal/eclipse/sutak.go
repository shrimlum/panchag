package eclipse

import "time"

// SchemeDrikCommon is the Drik-aligned Sutak / viewing school id.
const SchemeDrikCommon = "drik_common"

const (
	sutakSolarLead = 12 * time.Hour
	sutakLunarLead = 9 * time.Hour
)

// Sutak is the ritual impurity window around an eclipse.
type Sutak struct {
	Scheme     string    `json:"scheme"`
	Applies    bool      `json:"applies"`
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
}

// ComputeSutak returns drik_common Sutak: solar 12h / lunar 9h before first contact
// through end contact. Omits when first or end is missing.
func ComputeSutak(kind Kind, first, end *time.Time, applies bool) *Sutak {
	if first == nil || end == nil {
		return nil
	}
	lead := sutakSolarLead
	if kind == KindLunar {
		lead = sutakLunarLead
	}
	return &Sutak{
		Scheme:  SchemeDrikCommon,
		Applies: applies,
		Start:   first.Add(-lead),
		End:     *end,
	}
}

// sutakEndContact prefers fourth contact, else third.
func sutakEndContact(fourth, third *time.Time) *time.Time {
	if fourth != nil {
		return fourth
	}
	return third
}
