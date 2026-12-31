//go:build cgo && swiss

package panchang_test

import (
	"testing"
	"time"
)

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func localClockDiff(t *testing.T, got time.Time, tz, wantClock string) time.Duration {
	t.Helper()
	loc, err := time.LoadLocation(tz)
	if err != nil {
		t.Fatal(err)
	}
	g := got.In(loc)
	want, err := time.ParseInLocation("15:04:05", wantClock, loc)
	if err != nil {
		t.Fatal(err)
	}
	// Compare on the same civil date as got.
	want = time.Date(g.Year(), g.Month(), g.Day(), want.Hour(), want.Minute(), want.Second(), 0, loc)
	return absDuration(g.Sub(want))
}
