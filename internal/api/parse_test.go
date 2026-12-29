package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
)

func TestParseGregorianYearMonthBounds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		year    string
		month   string
		wantErr bool
		wantY   int
		wantM   time.Month
	}{
		{"ok", "2026", "9", false, 2026, time.September},
		{"min", "1", "1", false, 1, time.January},
		{"max", "9999", "12", false, 9999, time.December},
		{"zero", "0", "1", true, 0, 0},
		{"negative", "-1", "1", true, 0, 0},
		{"tooBig", "10000", "1", true, 0, 0},
		{"badMonth", "2026", "13", true, 0, 0},
		{"missingYear", "", "1", true, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?year="+tc.year+"&month="+tc.month, nil)
			y, m, err := parseGregorianYearMonth(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got year=%d month=%v", y, m)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if y != tc.wantY || m != tc.wantM {
				t.Fatalf("got %d %v want %d %v", y, m, tc.wantY, tc.wantM)
			}
		})
	}
}

func TestParseGregorianYearBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year    string
		wantErr bool
		want    int
	}{
		{"2026", false, 2026},
		{"0", true, 0},
		{"-1", true, 0},
		{"10000", true, 0},
	} {
		req := httptest.NewRequest(http.MethodGet, "/?year="+tc.year, nil)
		y, err := parseGregorianYear(req)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%s: expected error", tc.year)
			}
			continue
		}
		if err != nil || y != tc.want {
			t.Fatalf("%s: y=%d err=%v", tc.year, y, err)
		}
	}
}

func TestCivilTodayInTimezone(t *testing.T) {
	t.Parallel()
	// Nepal is UTC+5:45. At 2026-09-19 20:00 UTC it is already 2026-09-20 locally.
	now := time.Date(2026, 9, 19, 20, 0, 0, 0, time.UTC)
	got, err := civilTodayInTimezone("Asia/Kathmandu", now)
	if err != nil {
		t.Fatal(err)
	}
	y, m, d := got.Date()
	if y != 2026 || m != time.September || d != 20 {
		t.Fatalf("got %04d-%02d-%02d want 2026-09-20 (location civil today, not UTC)", y, m, d)
	}
	// UTC noon same instant stays previous UTC calendar day when forced to UTC tz.
	gotUTC, err := civilTodayInTimezone("UTC", now)
	if err != nil {
		t.Fatal(err)
	}
	uy, um, ud := gotUTC.Date()
	if uy != 2026 || um != time.September || ud != 19 {
		t.Fatalf("UTC tz: got %04d-%02d-%02d want 2026-09-19", uy, um, ud)
	}
}

func TestLocFromProtoOmitsDateUsesLocationToday(t *testing.T) {
	t.Parallel()
	prev := nowFn
	t.Cleanup(func() { nowFn = prev })
	nowFn = func() time.Time {
		return time.Date(2026, 9, 19, 20, 0, 0, 0, time.UTC)
	}
	lq, err := locFromProto(&panchangv1.LocationQuery{
		Lat: 27.7172, Lon: 85.324, Tz: "Asia/Kathmandu",
	})
	if err != nil {
		t.Fatal(err)
	}
	y, m, d := lq.Date.Date()
	if y != 2026 || m != time.September || d != 20 {
		t.Fatalf("muhurta/panchang default date %04d-%02d-%02d want 2026-09-20", y, m, d)
	}
}

func TestLocFromProtoInvalidTimezoneWithDate(t *testing.T) {
	t.Parallel()
	_, err := locFromProto(&panchangv1.LocationQuery{
		Lat: 27.7172, Lon: 85.324, Tz: "Not/A_Zone", Date: "2024-01-15",
	})
	if err == nil {
		t.Fatal("expected invalid timezone")
	}
}

func TestParseLocQueryInvalidLocation(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/?lat=999&lon=85&tz=UTC&date=2024-01-01", nil)
	_, err := parseLocQuery(req)
	if err == nil {
		t.Fatal("expected invalid location")
	}
}

func TestParseBSYearBounds(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/?year=10000", nil)
	if _, err := parseBSYear(req); err == nil {
		t.Fatal("expected error")
	}
	req = httptest.NewRequest(http.MethodGet, "/?year=2083", nil)
	y, err := parseBSYear(req)
	if err != nil || y != 2083 {
		t.Fatalf("y=%d err=%v", y, err)
	}
}
