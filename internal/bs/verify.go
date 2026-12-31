package bs

import (
	"fmt"
	"strconv"
)

// Diff summarizes disagreement between two calendars' month lengths.
type Diff struct {
	Year     int
	Month    int // 1–12, or 0 for year-total only
	Generated int
	Reference int
}

// CompareMonthLengths compares generated vs reference for overlapping years.
func CompareMonthLengths(generated, reference *Calendar) (matches, compared int, diffs []Diff) {
	for yStr, genMonths := range generated.Years {
		refMonths, ok := reference.Years[yStr]
		if !ok || len(genMonths) != 12 || len(refMonths) != 12 {
			continue
		}
		year, _ := strconv.Atoi(yStr)
		for m := 0; m < 12; m++ {
			compared++
			if genMonths[m] == refMonths[m] {
				matches++
				continue
			}
			diffs = append(diffs, Diff{
				Year: year, Month: m + 1,
				Generated: genMonths[m], Reference: refMonths[m],
			})
		}
	}
	return matches, compared, diffs
}

// FormatDiffReport returns a short human-readable summary.
func FormatDiffReport(matches, compared int, diffs []Diff) string {
	if compared == 0 {
		return "bs verify: no overlapping years"
	}
	pct := 100 * float64(matches) / float64(compared)
	s := fmt.Sprintf("bs verify: %d/%d month lengths match (%.2f%%); %d diffs",
		matches, compared, pct, len(diffs))
	maxShow := 20
	for i, d := range diffs {
		if i >= maxShow {
			s += fmt.Sprintf("\n  ... and %d more", len(diffs)-maxShow)
			break
		}
		s += fmt.Sprintf("\n  BS %d month %d: generated=%d reference=%d (Δ %+d)",
			d.Year, d.Month, d.Generated, d.Reference, d.Generated-d.Reference)
	}
	return s
}
