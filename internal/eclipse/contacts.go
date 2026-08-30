package eclipse

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// LocalView is observer-specific eclipse data.
type LocalView struct {
	Visible     bool        `json:"visible"`
	Type        Type        `json:"type"`
	Magnitude   float64     `json:"magnitude,omitempty"`
	Obscuration float64     `json:"obscuration,omitempty"`
	SunAlt      float64     `json:"sun_alt_deg,omitempty"`
	MoonAlt     float64     `json:"moon_alt_deg,omitempty"`
	Contacts    ContactsDTO `json:"contacts"`
}

// ContactsDTO is JSON-friendly contact times.
type ContactsDTO struct {
	Max         time.Time  `json:"max_time"`
	MaxLocal    string     `json:"max_local,omitempty"`
	First       *time.Time `json:"first_contact,omitempty"`
	FirstLocal  string     `json:"first_contact_local,omitempty"`
	Second      *time.Time `json:"second_contact,omitempty"`
	SecondLocal string     `json:"second_contact_local,omitempty"`
	Third       *time.Time `json:"third_contact,omitempty"`
	ThirdLocal  string     `json:"third_contact_local,omitempty"`
	Fourth      *time.Time `json:"fourth_contact,omitempty"`
	FourthLocal string     `json:"fourth_contact_local,omitempty"`
	// Lunar penumbral phase (informational; Sutak uses umbral first/fourth).
	PenumbralFirst       *time.Time `json:"penumbral_first_contact,omitempty"`
	PenumbralFirstLocal  string     `json:"penumbral_first_contact_local,omitempty"`
	PenumbralFourth      *time.Time `json:"penumbral_fourth_contact,omitempty"`
	PenumbralFourthLocal string     `json:"penumbral_fourth_contact_local,omitempty"`
}

// mapLocal converts ephemeris local data to API DTO with optional local clocks.
func mapLocal(loc *ephemeris.EclipseLocal, tz string) *LocalView {
	if loc == nil {
		return nil
	}
	lc, _ := domain.LoadLocation(tz)
	out := &LocalView{
		Visible: loc.Visible, Type: Type(loc.Type),
		Magnitude: loc.Magnitude, Obscuration: loc.Obscuration,
		SunAlt: loc.SunAlt, MoonAlt: loc.MoonAlt,
		Contacts: mapContacts(loc.Contacts, lc),
	}
	return out
}

func mapContacts(c ephemeris.EclipseContacts, loc *time.Location) ContactsDTO {
	dto := ContactsDTO{Max: c.Max}
	if loc != nil {
		dto.MaxLocal = domain.FormatLocalClock12(c.Max, loc)
	}
	dto.First, dto.FirstLocal = contactField(c.First, loc)
	dto.Second, dto.SecondLocal = contactField(c.Second, loc)
	dto.Third, dto.ThirdLocal = contactField(c.Third, loc)
	dto.Fourth, dto.FourthLocal = contactField(c.Fourth, loc)
	dto.PenumbralFirst, dto.PenumbralFirstLocal = contactField(c.PenumbralFirst, loc)
	dto.PenumbralFourth, dto.PenumbralFourthLocal = contactField(c.PenumbralFourth, loc)
	return dto
}

func contactField(t *time.Time, loc *time.Location) (*time.Time, string) {
	if t == nil {
		return nil, ""
	}
	local := ""
	if loc != nil {
		local = domain.FormatLocalClock12(*t, loc)
	}
	return t, local
}

// eventFromSE maps an ephemeris event to the public DTO.
func eventFromSE(e ephemeris.EclipseEvent, tz string) Eclipse {
	ev := Eclipse{
		Kind:      Kind(e.Kind),
		Type:      Type(e.Type),
		PeakTime:  e.Peak,
		Detail:    e.Detail,
		Source:    "se",
		Partial:   e.Partial,
		Total:     e.Total,
		Annular:   e.Annular,
		Penumbral: e.Penumbral,
	}
	if e.Longitude != 0 {
		ev.Longitude = e.Longitude
	}
	if e.Local != nil {
		ev.Local = mapLocal(e.Local, tz)
	}
	if loc, err := domain.LoadLocation(tz); err == nil && ev.Local != nil {
		ev.PeakLocal = domain.FormatLocalClock12(e.Peak, loc)
	}
	return ev
}

func filterVisible(evs []Eclipse, visibleOnly bool) []Eclipse {
	if !visibleOnly {
		return evs
	}
	out := make([]Eclipse, 0, len(evs))
	for _, e := range evs {
		if e.Local != nil && e.Local.Visible {
			out = append(out, e)
		}
	}
	return out
}
