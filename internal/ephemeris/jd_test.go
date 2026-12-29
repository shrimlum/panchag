package ephemeris_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestJulianDayRoundTrip(t *testing.T) {
	in := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)
	jd := ephemeris.TimeToJulianDay(in)
	out := ephemeris.JulianDayToTime(jd)
	if out.Sub(in).Abs() > time.Millisecond {
		t.Fatalf("%v vs %v", in, out)
	}
}

func TestJulianDayYear2300DoesNotOverflowUnixNano(t *testing.T) {
	in := time.Date(2300, 1, 1, 0, 0, 0, 0, time.UTC)
	jd := ephemeris.TimeToJulianDay(in)
	out := ephemeris.JulianDayToTime(jd)
	if out.Year() != 2300 || out.Month() != time.January || out.Day() != 1 {
		t.Fatalf("year 2300 mapped to %v (jd=%v)", out, jd)
	}
}

func TestNorm360(t *testing.T) {
	if g := ephemeris.Norm360(-10); g < 349.999 || g > 350.001 {
		t.Fatal(g)
	}
}

func TestParseAyanamsa(t *testing.T) {
	a, err := ephemeris.ParseAyanamsa("lahiri")
	if err != nil || a != ephemeris.AyanamsaLahiri {
		t.Fatal(a, err)
	}
	_, err = ephemeris.ParseAyanamsa("nope")
	if err == nil {
		t.Fatal("expected error")
	}
}
