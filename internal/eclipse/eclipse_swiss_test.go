//go:build cgo && swiss

package eclipse_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

func TestFindSwissSESource(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eph.Close() })

	svc := &eclipse.Service{Eph: eph}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) < 2 {
		t.Fatalf("expected several 2024 eclipses, got %d", len(evs))
	}
	for _, e := range evs {
		if e.Source != "se" {
			t.Fatalf("want source=se, got %q for %v", e.Source, e)
		}
	}
}
