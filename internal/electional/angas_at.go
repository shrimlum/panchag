package electional

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const angasSampleStep = 2 * time.Minute

// AngasAt holds angas sampled at one instant.
type AngasAt struct {
	Nakshatra   int
	YogaQuality string
	KaranaName  string
	ShukraCombust bool
	GuruCombust   bool
}

// AngasSampler returns angas at an instant (injectable for tests).
type AngasSampler func(ctx context.Context, t time.Time) (AngasAt, error)

// NewCachedAngasSampler samples Sun/Moon on a fixed step grid for one civil day.
func NewCachedAngasSampler(
	ctx context.Context,
	eph ephemeris.BodyLongitudes,
	loc domain.Location,
	aya ephemeris.Ayanamsa,
	sunrise, nextSunrise time.Time,
) AngasSampler {
	cache := map[int64]AngasAt{}
	return func(ctx context.Context, t time.Time) (AngasAt, error) {
		if eph == nil {
			return AngasAt{}, nil
		}
		if !nextSunrise.After(sunrise) {
			return sampleAngasAt(ctx, eph, loc, aya, t)
		}
		step := angasSampleStep
		idx := t.Sub(sunrise) / step
		if idx < 0 {
			idx = 0
		}
		maxIdx := nextSunrise.Sub(sunrise) / step
		if idx > maxIdx {
			idx = maxIdx
		}
		sampleT := sunrise.Add(idx * step)
		key := sampleT.Unix()
		if v, ok := cache[key]; ok {
			return v, nil
		}
		v, err := sampleAngasAt(ctx, eph, loc, aya, sampleT)
		if err != nil {
			return AngasAt{}, err
		}
		cache[key] = v
		return v, nil
	}
}

func sampleAngasAt(
	ctx context.Context,
	eph ephemeris.BodyLongitudes,
	loc domain.Location,
	aya ephemeris.Ayanamsa,
	t time.Time,
) (AngasAt, error) {
	jd := ephemeris.TimeToJulianDay(t.UTC())
	pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{
		ephemeris.Sun, ephemeris.Moon, ephemeris.Venus, ephemeris.Jupiter,
	})
	if err != nil {
		return AngasAt{}, err
	}
	var sunLon, moonLon, venusLon, jupiterLon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sunLon = p.Longitude
		case ephemeris.Moon:
			moonLon = p.Longitude
		case ephemeris.Venus:
			venusLon = p.Longitude
		case ephemeris.Jupiter:
			jupiterLon = p.Longitude
		}
	}
	tithi, nak, yoga, karana := anga.FromLongitudes(sunLon, moonLon)
	_ = tithi
	_ = loc
	return AngasAt{
		Nakshatra:     nak.Number,
		YogaQuality:   yoga.Quality,
		KaranaName:    karana.Name,
		ShukraCombust: IsCombust(sunLon, venusLon, shukraCombustOrbDeg),
		GuruCombust:   IsCombust(sunLon, jupiterLon, guruCombustOrbDeg),
	}, nil
}
