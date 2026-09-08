package season

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	coarseStep   = 12 * time.Hour
	refineIters  = 48
	lonTolerance = 1e-5 // degrees
)

// TropicalSun provides tropical ecliptic Sun longitude.
type TropicalSun interface {
	TropicalSunLongitude(ctx context.Context, jd domain.JulianDay) (lon float64, err error)
}

// Event is one tropical cardinal crossing.
type Event struct {
	Kind      Kind      `json:"kind"`
	NameEN    string    `json:"name_en"`
	NameNE    string    `json:"name_ne"`
	Time      time.Time `json:"time"`
	TimeLocal string    `json:"time_local,omitempty"`
	Longitude float64   `json:"longitude"`
	Scheme    string    `json:"scheme"`
}

// CrossingFinder locates Sun tropical longitude crossings.
type CrossingFinder struct {
	Sun TropicalSun
}

// NewCrossingFinder constructs a finder over the given TropicalSun port.
func NewCrossingFinder(sun TropicalSun) *CrossingFinder {
	return &CrossingFinder{Sun: sun}
}

// FindInRange returns all four cardinal crossings that fall in [from, to).
func (f *CrossingFinder) FindInRange(ctx context.Context, from, to time.Time) ([]Event, error) {
	if f == nil || f.Sun == nil {
		return nil, fmt.Errorf("season: nil TropicalSun")
	}
	if !to.After(from) {
		return nil, fmt.Errorf("season: empty range")
	}
	var out []Event
	prevT := from
	prevLon, err := f.sunLon(ctx, prevT)
	if err != nil {
		return nil, err
	}
	for t := from.Add(coarseStep); t.Before(to); t = t.Add(coarseStep) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		lon, err := f.sunLon(ctx, t)
		if err != nil {
			return nil, err
		}
		for _, k := range AllKinds() {
			target := TargetLongitude(k)
			if crossedTarget(prevLon, lon, target) {
				tm, err := f.RefineCrossing(ctx, prevT, t, target)
				if err != nil {
					return nil, err
				}
				if !tm.Before(from) && tm.Before(to) {
					en, ne := Names(k)
					out = append(out, Event{
						Kind: k, NameEN: en, NameNE: ne,
						Time: tm.UTC(), Longitude: target, Scheme: SchemeTropicalSunCardinalsV1,
					})
				}
			}
		}
		prevT, prevLon = t, lon
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return dedupeByKindTime(out), nil
}

// RefineCrossing binary-searches [lo, hi] for tropical lon = target.
func (f *CrossingFinder) RefineCrossing(ctx context.Context, lo, hi time.Time, target float64) (time.Time, error) {
	lonLo, err := f.sunLon(ctx, lo)
	if err != nil {
		return time.Time{}, err
	}
	for i := 0; i < refineIters; i++ {
		mid := lo.Add(hi.Sub(lo) / 2)
		lon, err := f.sunLon(ctx, mid)
		if err != nil {
			return time.Time{}, err
		}
		if math.Abs(angleDiff(lon, target)) < lonTolerance {
			return mid.UTC(), nil
		}
		if crossedTarget(lonLo, lon, target) {
			hi = mid
		} else {
			lo = mid
			lonLo = lon
		}
	}
	return hi.UTC(), nil
}

func (f *CrossingFinder) sunLon(ctx context.Context, t time.Time) (float64, error) {
	return f.Sun.TropicalSunLongitude(ctx, ephemeris.TimeToJulianDay(t.UTC()))
}

func crossedTarget(start, cur, target float64) bool {
	start = ephemeris.Norm360(start)
	cur = ephemeris.Norm360(cur)
	target = ephemeris.Norm360(target)
	need := ephemeris.Norm360(target - start)
	got := ephemeris.Norm360(cur - start)
	// Ignore tiny/no motion or full wrap noise when sample didn't advance past target.
	if got < 1e-12 {
		return false
	}
	return got+1e-9 >= need && need > 1e-12
}

func angleDiff(a, b float64) float64 {
	d := ephemeris.Norm360(a - b)
	if d > 180 {
		d -= 360
	}
	return d
}

func dedupeByKindTime(in []Event) []Event {
	if len(in) == 0 {
		return in
	}
	out := make([]Event, 0, len(in))
	seen := map[Kind]time.Time{}
	for _, e := range in {
		if prev, ok := seen[e.Kind]; ok && math.Abs(prev.Sub(e.Time).Seconds()) < 3600 {
			continue
		}
		seen[e.Kind] = e.Time
		out = append(out, e)
	}
	return out
}
