package electional

import (
	"fmt"
	"time"
)

// LifeDay returns the life day counting birth civil date as day 1 in loc.
func LifeDay(birth, query time.Time, loc *time.Location) int {
	b := civilDate(birth, loc)
	q := civilDate(query, loc)
	days := int(q.Sub(b).Hours() / 24)
	return days + 1
}

// ExpectedLifeDayDates returns YYYY-MM-DD civil dates for the given life days.
func ExpectedLifeDayDates(birth time.Time, loc *time.Location, lifeDays ...int) []string {
	b := civilDate(birth, loc)
	out := make([]string, 0, len(lifeDays))
	for _, ld := range lifeDays {
		if ld < 1 {
			continue
		}
		d := b.AddDate(0, 0, ld-1)
		out = append(out, d.Format("2006-01-02"))
	}
	return out
}

func civilDate(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// AnchorContext carries birth-date inputs for life-day gates.
type AnchorContext struct {
	BirthDate time.Time
	QueryDate time.Time
	Location  *time.Location
}

// LifeDayValue returns the computed life day when birth is set; 0 otherwise.
func (a AnchorContext) LifeDayValue() int {
	if a.BirthDate.IsZero() || a.QueryDate.IsZero() || a.Location == nil {
		return 0
	}
	return LifeDay(a.BirthDate, a.QueryDate, a.Location)
}

// FormatAllowedLifeDays renders allowed life days for notes.
func FormatAllowedLifeDays(days []int) string {
	if len(days) == 0 {
		return ""
	}
	s := fmt.Sprintf("%d", days[0])
	for i := 1; i < len(days); i++ {
		s += fmt.Sprintf("|%d", days[i])
	}
	return s
}
