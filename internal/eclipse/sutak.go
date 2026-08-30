package eclipse

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

// SchemeTraditional is the Sutak / viewing school: mean prahar leads
// (solar 12h / lunar 9h / kids-old-sick 3h), visibility-gated.
const SchemeTraditional = "traditional"

const (
	sutakSolarLead   = 12 * time.Hour // 4 mean prahars
	sutakLunarLead   = 9 * time.Hour  // 3 mean prahars
	sutakRelaxedLead = 3 * time.Hour  // 1 mean prahar
)

// SutakRelaxed is the shorter window for children, elderly, and the sick
// (1 mean prahar before eclipse).
type SutakRelaxed struct {
	Label      string    `json:"label"` // kids_old_sick
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
}

// Sutak is the ritual impurity window around an eclipse.
type Sutak struct {
	Scheme     string        `json:"scheme"`
	Applies    bool          `json:"applies"`
	Start      time.Time     `json:"start_time"`
	End        time.Time     `json:"end_time"`
	StartLocal string        `json:"start_local,omitempty"`
	EndLocal   string        `json:"end_local,omitempty"`
	Relaxed    *SutakRelaxed `json:"relaxed,omitempty"`
}

// ComputeSutak returns traditional Sutak from first→end contacts.
// Solar: 12h before first contact; lunar: 9h; relaxed (kids/old/sick): 3h.
// Ends at last contact (moksha).
func ComputeSutak(kind Kind, first, end *time.Time, applies bool) *Sutak {
	if first == nil || end == nil {
		return nil
	}
	lead := sutakSolarLead
	if kind == KindLunar {
		lead = sutakLunarLead
	}
	return &Sutak{
		Scheme:  SchemeTraditional,
		Applies: applies,
		Start:   first.Add(-lead),
		End:     *end,
		Relaxed: &SutakRelaxed{
			Label: "kids_old_sick",
			Start: first.Add(-sutakRelaxedLead),
			End:   *end,
		},
	}
}

// sutakEndContact prefers fourth contact, else third.
func sutakEndContact(fourth, third *time.Time) *time.Time {
	if fourth != nil {
		return fourth
	}
	return third
}

func attachSutakLocals(s *Sutak, loc *time.Location) {
	if s == nil || loc == nil {
		return
	}
	s.StartLocal = domain.FormatLocalClock12(s.Start, loc)
	s.EndLocal = domain.FormatLocalClock12(s.End, loc)
	if s.Relaxed != nil {
		s.Relaxed.StartLocal = domain.FormatLocalClock12(s.Relaxed.Start, loc)
		s.Relaxed.EndLocal = domain.FormatLocalClock12(s.Relaxed.End, loc)
	}
}
