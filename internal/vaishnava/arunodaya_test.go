package vaishnava_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/vaishnava"
)

func TestArunodayaInstant(t *testing.T) {
	sr := time.Date(2026, 9, 3, 11, 18, 0, 0, time.UTC)
	got := vaishnava.ArunodayaInstant(sr)
	want := sr.Add(-96 * time.Minute)
	if !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if vaishnava.ArunodayaLead != 96*time.Minute {
		t.Fatalf("lead=%v", vaishnava.ArunodayaLead)
	}
}
