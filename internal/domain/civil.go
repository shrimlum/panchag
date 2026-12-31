package domain

import "time"

// DateOnlyUTC reports whether t is a YYYY-MM-DD value stored as UTC midnight.
func DateOnlyUTC(t time.Time) bool {
	if t.IsZero() {
		return false
	}
	u := t.UTC()
	return u.Hour() == 0 && u.Minute() == 0 && u.Second() == 0 && u.Nanosecond() == 0 &&
		(t.Location() == time.UTC || t.Location() == time.Local)
}

// CivilYMD returns the civil year, month, and day for t in loc.
// API date-only values are UTC midnight and keep that calendar date.
func CivilYMD(t time.Time, loc *time.Location) (int, time.Month, int) {
	if DateOnlyUTC(t) || loc == nil {
		return t.UTC().Date()
	}
	return t.In(loc).Date()
}

// CivilDateUTC returns midnight UTC for the civil date of t in loc.
func CivilDateUTC(t time.Time, loc *time.Location) time.Time {
	y, m, d := CivilYMD(t, loc)
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
