package electional

import (
	"fmt"
	"sort"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional/sutak"
)

const sutakSolarLead = 12 * time.Hour

// SutakInterval is a ritual impurity window around an eclipse.
type SutakInterval = sutak.Interval

// BSConverter resolves Bikram Sambat years for eclipse range caching.
type BSConverter interface {
	BSYearFromAD(ad time.Time) (int, error)
	YearADBounds(bsYear int) (start, end time.Time, err error)
}

// DayOverlapsSutak reports whether civil day [sunrise, nextSunrise) overlaps any Sutak window.
func DayOverlapsSutak(sunrise, nextSunrise time.Time, intervals []SutakInterval) bool {
	return sutak.DayOverlaps(sunrise, nextSunrise, intervals)
}

// SutakIntervalsFromEclipses extracts applicable Sutak windows from eclipse API results.
func SutakIntervalsFromEclipses(evs []eclipse.Eclipse) []SutakInterval {
	return sutak.FromEclipses(evs)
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
	return sutak.Merge(list...)
}
