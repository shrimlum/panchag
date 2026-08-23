package muhurta

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// LagnaWindow is one Udaya Lagna (rising sign) span.
type LagnaWindow struct {
	Sign       string    `json:"sign"`
	SignNumber int       `json:"sign_number"`
	Lord       string    `json:"lord,omitempty"`
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
}

var signLords = [12]string{
	"Mars", "Venus", "Mercury", "Moon", "Sun", "Mercury",
	"Venus", "Mars", "Jupiter", "Saturn", "Saturn", "Jupiter",
}

// UdayaLagna samples the sidereal ascendant from start→end and emits sign spans.
// step controls sampling; ~2–4 minutes is enough for sign boundaries.
func UdayaLagna(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	loc domain.Location,
	start, end time.Time,
	aya ephemeris.Ayanamsa,
	step time.Duration,
) ([]LagnaWindow, error) {
	if eph == nil {
		return nil, fmt.Errorf("muhurta: nil ephemeris")
	}
	if !end.After(start) {
		return nil, nil
	}
	if step <= 0 {
		step = 2 * time.Minute
	}
	var out []LagnaWindow
	var cur *LagnaWindow
	for t := start; !t.After(end); t = t.Add(step) {
		if t.After(end) {
			t = end
		}
		jd := ephemeris.TimeToJulianDay(t)
		asc, err := eph.Ascendant(ctx, jd, loc, aya)
		if err != nil {
			return nil, err
		}
		num, name := anga.SignFromLongitude(asc)
		if cur == nil {
			cur = &LagnaWindow{
				Sign: name, SignNumber: num, Lord: signLords[num-1],
				Start: t, End: t,
			}
			continue
		}
		if num != cur.SignNumber {
			cur.End = t
			out = append(out, *cur)
			cur = &LagnaWindow{
				Sign: name, SignNumber: num, Lord: signLords[num-1],
				Start: t, End: t,
			}
		} else {
			cur.End = t
		}
		if !t.Before(end) {
			break
		}
	}
	if cur != nil {
		cur.End = end
		out = append(out, *cur)
	}
	return out, nil
}
