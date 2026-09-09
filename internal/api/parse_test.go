package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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
