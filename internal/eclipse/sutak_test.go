package eclipse_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
)

func TestComputeSutakSolar12h(t *testing.T) {
	first := time.Date(2024, 4, 8, 16, 0, 0, 0, time.UTC)
	end := time.Date(2024, 4, 8, 20, 0, 0, 0, time.UTC)
	s := eclipse.ComputeSutak(eclipse.KindSolar, &first, &end, true)
	if s == nil {
		t.Fatal("expected sutak")
	}
	if s.Scheme != eclipse.SchemeTraditional || !s.Applies {
		t.Fatalf("%+v", s)
	}
	wantStart := first.Add(-12 * time.Hour)
	if !s.Start.Equal(wantStart) || !s.End.Equal(end) {
		t.Fatalf("start=%v end=%v", s.Start, s.End)
	}
	if s.Relaxed == nil || !s.Relaxed.Start.Equal(first.Add(-3*time.Hour)) {
		t.Fatalf("relaxed=%+v", s.Relaxed)
	}
}

func TestComputeSutakLunar9h(t *testing.T) {
	first := time.Date(2024, 3, 25, 6, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 25, 9, 0, 0, 0, time.UTC)
	s := eclipse.ComputeSutak(eclipse.KindLunar, &first, &end, false)
	if s == nil || s.Applies {
		t.Fatalf("%+v", s)
	}
	wantStart := first.Add(-9 * time.Hour)
	if !s.Start.Equal(wantStart) || !s.End.Equal(end) {
		t.Fatalf("start=%v end=%v", s.Start, s.End)
	}
	if s.Relaxed == nil || !s.Relaxed.Start.Equal(first.Add(-3*time.Hour)) {
		t.Fatalf("relaxed=%+v", s.Relaxed)
	}
}

func TestComputeSutakOmitMissingContacts(t *testing.T) {
	first := time.Date(2024, 4, 8, 16, 0, 0, 0, time.UTC)
	if eclipse.ComputeSutak(eclipse.KindSolar, nil, &first, true) != nil {
		t.Fatal("want nil without first")
	}
	if eclipse.ComputeSutak(eclipse.KindSolar, &first, nil, true) != nil {
		t.Fatal("want nil without end")
	}
}

func TestSutakEndContactPrefersFourth(t *testing.T) {
	third := time.Date(2024, 4, 8, 19, 0, 0, 0, time.UTC)
	fourth := time.Date(2024, 4, 8, 20, 0, 0, 0, time.UTC)
	got := eclipse.SutakEndContactForTest(&fourth, &third)
	if got == nil || !got.Equal(fourth) {
		t.Fatalf("got %v", got)
	}
	got = eclipse.SutakEndContactForTest(nil, &third)
	if got == nil || !got.Equal(third) {
		t.Fatalf("got %v", got)
	}
	if eclipse.SutakEndContactForTest(nil, nil) != nil {
		t.Fatal("want nil")
	}
}
