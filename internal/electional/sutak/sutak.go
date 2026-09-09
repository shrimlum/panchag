// Package sutak computes ritual impurity (sutak) intervals around eclipses.
package sutak

import (
	"sort"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
)

// Interval is a ritual impurity window around an eclipse.
type Interval struct {
	Start time.Time
	End   time.Time
}

// DayOverlaps reports whether civil day [sunrise, nextSunrise) overlaps any Sutak window.
func DayOverlaps(sunrise, nextSunrise time.Time, intervals []Interval) bool {
	if len(intervals) == 0 || !nextSunrise.After(sunrise) {
		return false
	}
	for _, s := range intervals {
		if sunrise.Before(s.End) && s.Start.Before(nextSunrise) {
			return true
		}
	}
	return false
}

// FromEclipses extracts applicable Sutak windows from eclipse API results.
func FromEclipses(evs []eclipse.Eclipse) []Interval {
	var out []Interval
	for _, ev := range evs {
		if ev.Sutak == nil || !ev.Sutak.Applies {
			continue
		}
		out = append(out, Interval{Start: ev.Sutak.Start, End: ev.Sutak.End})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

// Merge deduplicates overlapping Sutak windows.
func Merge(list ...[]Interval) []Interval {
	var all []Interval
	for _, part := range list {
		all = append(all, part...)
	}
	if len(all) == 0 {
		return nil
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Start.Before(all[j].Start) })
	out := []Interval{all[0]}
	for i := 1; i < len(all); i++ {
		last := &out[len(out)-1]
		cur := all[i]
		if !cur.Start.After(last.End) {
			if cur.End.After(last.End) {
				last.End = cur.End
			}
			continue
		}
		out = append(out, cur)
	}
	return out
}
