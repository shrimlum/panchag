package eclipse

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// enrichCultural attaches Sutak, moon/sun signs, nakshatra, rashi impacts, and viewing.
func enrichCultural(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	ev *Eclipse,
	global ephemeris.EclipseContacts,
	aya ephemeris.Ayanamsa,
	tz string,
	hasLoc bool,
) error {
	if ev == nil {
		return nil
	}
	first, end := resolveSutakContacts(ev, global)
	applies := true
	if hasLoc {
		applies = ev.Local != nil && ev.Local.Visible
	}
	if s := ComputeSutak(ev.Kind, first, end, applies); s != nil {
		if loc, err := domain.LoadLocation(tz); err == nil && loc != nil {
			s.StartLocal = domain.FormatLocalClock12(s.Start, loc)
			s.EndLocal = domain.FormatLocalClock12(s.End, loc)
		}
		ev.Sutak = s
	}

	visible := ev.Local != nil && ev.Local.Visible
	v := ComputeViewing(ev.Kind, hasLoc, visible)
	ev.Viewing = &v

	if eph == nil {
		return nil
	}
	jd := ephemeris.TimeToJulianDay(ev.PeakTime.UTC())
	ps, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
	if err != nil {
		return err
	}
	var sunLon, moonLon float64
	var haveSun, haveMoon bool
	for _, p := range ps {
		switch p.Body {
		case ephemeris.Sun:
			sunLon = p.Longitude
			haveSun = true
		case ephemeris.Moon:
			moonLon = p.Longitude
			haveMoon = true
		}
	}
	if haveMoon {
		ms := MoonSignAt(moonLon)
		ev.MoonSign = &ms
		nak := NakshatraAt(moonLon)
		ev.MoonNakshatra = &nak
	}
	if haveSun {
		ss := MoonSignAt(sunLon)
		ev.SunSign = &ss
	}
	if ev.MoonSign != nil {
		nakNum := 0
		if ev.MoonNakshatra != nil {
			nakNum = ev.MoonNakshatra.Number
		}
		sunNum := 0
		if ev.SunSign != nil {
			sunNum = ev.SunSign.Number
		}
		ri := ComputeRashiImpacts(ev.MoonSign.Number, nakNum, sunNum)
		ev.RashiImpacts = &ri
	}
	return nil
}

// resolveSutakContacts prefers local contacts when the eclipse is visible locally;
// otherwise uses global contacts. Partial lunar events often expose only
// second/third (umbral) contacts — treat those as start/end when first/fourth absent.
func resolveSutakContacts(ev *Eclipse, global ephemeris.EclipseContacts) (first, end *time.Time) {
	if ev.Local != nil && ev.Local.Visible {
		c := ev.Local.Contacts
		start := c.First
		if start == nil {
			start = c.Second
		}
		finish := sutakEndContact(c.Fourth, c.Third)
		if start != nil && finish != nil {
			return start, finish
		}
	}
	start := global.First
	if start == nil {
		start = global.Second
	}
	return start, sutakEndContact(global.Fourth, global.Third)
}
