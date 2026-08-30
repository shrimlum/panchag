package electional

import (
	"fmt"
	"sort"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
)

const sutakSolarLead = 12 * time.Hour

// SutakInterval is a ritual impurity window around an eclipse.
type SutakInterval struct {
	Start time.Time
	End   time.Time
}

// BSConverter resolves Bikram Sambat years for eclipse range caching.
type BSConverter interface {
	BSYearFromAD(ad time.Time) (int, error)
	YearADBounds(bsYear int) (start, end time.Time, err error)
}

// DayOverlapsSutak reports whether civil day [sunrise, nextSunrise) overlaps any Sutak window.
func DayOverlapsSutak(sunrise, nextSunrise time.Time, intervals []SutakInterval) bool {
	if len(intervals) == 0 || !nextSunrise.After(sunrise) {
		return false
	}
	day := interval{sunrise, nextSunrise}
	for _, s := range intervals {
		if overlaps(day, interval{s.Start, s.End}) {
			return true
		}
	}
	return false
}

// SutakIntervalsFromEclipses extracts applicable Sutak windows from eclipse API results.
func SutakIntervalsFromEclipses(evs []eclipse.Eclipse) []SutakInterval {
	var out []SutakInterval
	for _, ev := range evs {
		if ev.Sutak == nil || !ev.Sutak.Applies {
			continue
		}
		out = append(out, SutakInterval{Start: ev.Sutak.Start, End: ev.Sutak.End})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

// ResolveBSYears returns sorted unique BS years touched by [start, end] inclusive.
func ResolveBSYears(bs BSConverter, start, end time.Time) ([]int, error) {
	if bs == nil {
		return nil, fmt.Errorf("electional: nil BS converter")
	}
	seen := map[int]bool{}
	add := func(t time.Time) error {
		y, err := bs.BSYearFromAD(t)
		if err != nil {
			return err
		}
		if y > 0 {
			seen[y] = true
		}
		return nil
	}
	if err := add(start); err != nil {
		return nil, err
	}
	if err := add(end); err != nil {
		return nil, err
	}
	out := make([]int, 0, len(seen))
	for y := range seen {
		out = append(out, y)
	}
	sort.Ints(out)
	return out, nil
}

// MergeSutakIntervals deduplicates overlapping Sutak windows.
func MergeSutakIntervals(list ...[]SutakInterval) []SutakInterval {
	var all []SutakInterval
	for _, part := range list {
		all = append(all, part...)
	}
	if len(all) == 0 {
		return nil
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Start.Before(all[j].Start) })
	out := []SutakInterval{all[0]}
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
