package domain_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

func TestRoundToLocalMinute(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	// 19:42:58.850 → 19:43
	raw := time.Date(2026, 8, 20, 19, 42, 58, 850000000, loc)
	got := domain.RoundToLocalMinute(raw, loc)
	want := time.Date(2026, 8, 20, 19, 43, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if s := domain.FormatLocalClock12(raw, loc); s != "7:43 PM" {
		t.Fatalf("12h=%q", s)
	}
	// 06:04:01 → 06:04
	sr := time.Date(2026, 8, 20, 6, 4, 1, 796000000, loc)
	if s := domain.FormatLocalClock12(sr, loc); s != "6:04 AM" {
		t.Fatalf("sunrise 12h=%q", s)
	}
	// Exact :30 rounds up
	half := time.Date(2026, 8, 20, 12, 0, 30, 0, loc)
	if s := domain.FormatLocalClock12(half, loc); s != "12:01 PM" {
		t.Fatalf("half=%q", s)
	}
}
