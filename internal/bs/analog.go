package bs

import (
	"fmt"
	"strconv"
)

// AnalogMonthLengths forecasts civil month lengths for year by copying the
// most recent earlier civil year whose astronomical month lengths match.
// analogYear is 0 when no matching civil year exists and the astro lengths
// are returned unchanged.
func AnalogMonthLengths(astro, civil *Calendar, year int) (months []int, analogYear int, err error) {
	if astro == nil || civil == nil {
		return nil, 0, fmt.Errorf("bs: nil astro or civil calendar")
	}
	target, ok := astro.Years[strconv.Itoa(year)]
	if !ok || len(target) != 12 {
		return nil, 0, fmt.Errorf("%w: astro year %d", ErrOutOfRange, year)
	}
	bestYear := 0
	for yStr, civilMonths := range civil.Years {
		y, convErr := strconv.Atoi(yStr)
		if convErr != nil || y >= year || len(civilMonths) != 12 {
			continue
		}
		astroMonths, hasAstro := astro.Years[yStr]
		if !hasAstro || len(astroMonths) != 12 {
			continue
		}
		if !sameMonths(astroMonths, target) {
			continue
		}
		if y > bestYear {
			bestYear = y
		}
	}
	if bestYear == 0 {
		cp := make([]int, 12)
		copy(cp, target)
		return cp, 0, nil
	}
	src := civil.Years[strconv.Itoa(bestYear)]
	cp := make([]int, 12)
	copy(cp, src)
	return cp, bestYear, nil
}

func sameMonths(a, b []int) bool {
	if len(a) != 12 || len(b) != 12 {
		return false
	}
	for i := 0; i < 12; i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
