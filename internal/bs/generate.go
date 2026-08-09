package bs

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// Kathmandu is the default location for Nepali BS generation / verification.
var Kathmandu = domain.Location{
	Latitude:  27.7172,
	Longitude: 85.3240,
	Timezone:  "Asia/Kathmandu",
	Altitude:  1400,
}

// Generator builds BS month-length calendars from sankranti astronomy.
type Generator struct {
	Sankranti *sankranti.Service
	Location  domain.Location
	Ayanamsa  ephemeris.Ayanamsa
}

// GenerateRange builds calendars for inclusive BS years [fromYear, toYear].
func (g *Generator) GenerateRange(ctx context.Context, fromYear, toYear int) (*Calendar, error) {
	if g.Sankranti == nil {
		return nil, fmt.Errorf("bs: nil sankranti service")
	}
	if fromYear > toYear {
		return nil, fmt.Errorf("bs: bad year range")
	}
	loc := g.Location
	if loc.Timezone == "" {
		loc = Kathmandu
	}
	aya := g.Ayanamsa // zero value is AyanamsaLahiri

	years := map[string][]int{}
	var firstBaisakh time.Time
	for y := fromYear; y <= toYear; y++ {
		lengths, baisakh1, err := g.yearMonthLengths(ctx, loc, aya, y)
		if err != nil {
			return nil, fmt.Errorf("BS %d: %w", y, err)
		}
		years[fmt.Sprintf("%d", y)] = lengths
		if y == fromYear {
			firstBaisakh = baisakh1
		}
	}

	cal := &Calendar{
		Scheme:      SchemeGenerated,
		Description: "Nepali solar Bikram Sambat month lengths generated from nirayana sankranti (panchang)",
		Location:    fmt.Sprintf("%.4f,%.4f %s", loc.Latitude, loc.Longitude, loc.Timezone),
		Ayanamsa:    aya.String(),
		EpochBSYear: fromYear,
		EpochAD:     firstBaisakh.Format("2006-01-02"),
		Years:       years,
	}
	return cal, nil
}

func (g *Generator) yearMonthLengths(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, bsYear int) ([]int, time.Time, error) {
	// BS year Y begins near mid-April of CE (Y-57).
	ce := bsYear - 57
	locTZ, err := domain.LoadLocation(loc.Timezone)
	if err != nil {
		return nil, time.Time{}, err
	}
	searchFrom := time.Date(ce, time.March, 1, 0, 0, 0, 0, locTZ)

	// Find Mesh (into sign 1) ingress at/after searchFrom.
	ing, err := g.findIngressInto(ctx, searchFrom, aya, 1)
	if err != nil {
		return nil, time.Time{}, err
	}
	obs := make([]time.Time, 0, 13)
	o0, err := g.Sankranti.ObservationCivilDate(ctx, loc, aya, ing)
	if err != nil {
		return nil, time.Time{}, err
	}
	obs = append(obs, o0)

	cur := ing.Time.Add(time.Minute)
	for sign := 2; sign <= 12; sign++ {
		ing, err = g.findIngressInto(ctx, cur, aya, sign)
		if err != nil {
			return nil, time.Time{}, err
		}
		o, err := g.Sankranti.ObservationCivilDate(ctx, loc, aya, ing)
		if err != nil {
			return nil, time.Time{}, err
		}
		obs = append(obs, o)
		cur = ing.Time.Add(time.Minute)
	}
	// Next Mesh = start of next BS year.
	ing, err = g.findIngressInto(ctx, cur, aya, 1)
	if err != nil {
		return nil, time.Time{}, err
	}
	oEnd, err := g.Sankranti.ObservationCivilDate(ctx, loc, aya, ing)
	if err != nil {
		return nil, time.Time{}, err
	}
	obs = append(obs, oEnd)

	lengths := make([]int, 12)
	for i := 0; i < 12; i++ {
		d := int(obs[i+1].Sub(obs[i]).Hours() / 24)
		if d < 28 || d > 33 {
			return nil, time.Time{}, fmt.Errorf("month %d length %d out of expected 29–32 range (obs %s → %s)",
				i+1, d, obs[i].Format("2006-01-02"), obs[i+1].Format("2006-01-02"))
		}
		lengths[i] = d
	}
	return lengths, obs[0], nil
}

func (g *Generator) findIngressInto(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa, intoSign int) (*sankranti.Ingress, error) {
	t := from
	for i := 0; i < 16; i++ {
		ing, err := g.Sankranti.NextIngress(ctx, t, aya)
		if err != nil {
			return nil, err
		}
		if ing.IntoSign == intoSign {
			return ing, nil
		}
		t = ing.Time.Add(time.Minute)
	}
	return nil, fmt.Errorf("sankranti into sign %d not found near %v", intoSign, from)
}
