package bs

import (
	"fmt"
	"time"
)

// DayAgreement compares civil-day BS labels from two calendars over a range.
type DayAgreement struct {
	Compared int
	Exact    int
	OffBy1   int // generated BS for day D equals reference BS for D±1
	Worse    int
}

// CompareDayLabels walks each AD day and compares BS labels from both calendars.
func CompareDayLabels(generated, reference *Calendar, fromAD, toAD time.Time) DayAgreement {
	var a DayAgreement
	for d := fromAD; !d.After(toAD); d = d.AddDate(0, 0, 1) {
		g, err1 := generated.FromAD(d)
		r, err2 := reference.FromAD(d)
		if err1 != nil || err2 != nil {
			continue
		}
		a.Compared++
		if sameDate(g, r) {
			a.Exact++
			continue
		}
		rPrev, e1 := reference.FromAD(d.AddDate(0, 0, -1))
		rNext, e2 := reference.FromAD(d.AddDate(0, 0, 1))
		if (e1 == nil && sameDate(g, rPrev)) || (e2 == nil && sameDate(g, rNext)) {
			a.OffBy1++
			continue
		}
		a.Worse++
	}
	return a
}

func sameDate(a, b Date) bool {
	return a.Year == b.Year && a.Month == b.Month && a.Day == b.Day
}

// FormatDayAgreement is a short summary line.
func FormatDayAgreement(a DayAgreement) string {
	if a.Compared == 0 {
		return "bs day verify: no overlapping days"
	}
	pct := 100 * float64(a.Exact) / float64(a.Compared)
	pct1 := 100 * float64(a.Exact+a.OffBy1) / float64(a.Compared)
	return fmt.Sprintf("bs day verify: exact %d/%d (%.2f%%); within±1 %d (%.2f%%); worse %d",
		a.Exact, a.Compared, pct, a.Exact+a.OffBy1, pct1, a.Worse)
}
