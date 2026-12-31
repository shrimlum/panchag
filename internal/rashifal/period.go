package rashifal

import (
	"time"
)

// PeriodKind identifies the Gregorian window kind.
type PeriodKind string

const (
	PeriodDay   PeriodKind = "day"
	PeriodWeek  PeriodKind = "week"
	PeriodMonth PeriodKind = "month"
	PeriodYear  PeriodKind = "year"
)

// civilDate is a timezone-naive Gregorian Y-M-D used for sampling.
type civilDate struct {
	Year  int
	Month time.Month
	Day   int
}

func (c civilDate) Time() time.Time {
	return time.Date(c.Year, c.Month, c.Day, 0, 0, 0, 0, time.UTC)
}

func (c civilDate) String() string {
	return c.Time().Format("2006-01-02")
}

func civilFromTime(t time.Time) civilDate {
	y, m, d := t.Date()
	return civilDate{Year: y, Month: m, Day: d}
}

// weekBoundsMonSun returns Monday and Sunday civil dates for the ISO-style week
// containing date, interpreted in locTZ for weekday.
func weekBoundsMonSun(date time.Time, locTZ *time.Location) (from, to civilDate) {
	local := time.Date(date.Year(), date.Month(), date.Day(), 12, 0, 0, 0, locTZ)
	// Go: Sunday=0 … Saturday=6. Shift so Monday=0.
	wd := int(local.Weekday())
	offsetFromMon := (wd + 6) % 7
	mon := local.AddDate(0, 0, -offsetFromMon)
	sun := mon.AddDate(0, 0, 6)
	return civilFromTime(mon), civilFromTime(sun)
}

// monthBounds returns first and last civil day of Gregorian year/month.
func monthBounds(year int, month time.Month) (from, to civilDate) {
	from = civilDate{Year: year, Month: month, Day: 1}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	to = civilFromTime(last)
	return from, to
}

// yearBounds returns Jan 1 and Dec 31 of year.
func yearBounds(year int) (from, to civilDate) {
	return civilDate{Year: year, Month: time.January, Day: 1},
		civilDate{Year: year, Month: time.December, Day: 31}
}

// sampleDays returns civil dates to evaluate within [from, to] inclusive.
func sampleDays(kind PeriodKind, from, to civilDate) []civilDate {
	switch kind {
	case PeriodDay:
		return []civilDate{from}
	case PeriodWeek:
		var out []civilDate
		for d := from.Time(); !d.After(to.Time()); d = d.AddDate(0, 0, 1) {
			out = append(out, civilFromTime(d))
		}
		return out
	case PeriodMonth:
		// Every 3rd day starting at day 1.
		var out []civilDate
		for d := from.Time(); !d.After(to.Time()); d = d.AddDate(0, 0, 3) {
			out = append(out, civilFromTime(d))
		}
		return out
	case PeriodYear:
		var out []civilDate
		for m := time.January; m <= time.December; m++ {
			out = append(out, civilDate{Year: from.Year, Month: m, Day: 1})
		}
		return out
	default:
		return []civilDate{from}
	}
}

// midSample picks a representative sample index near the middle of samples.
func midSample(n int) int {
	if n <= 0 {
		return 0
	}
	return n / 2
}
