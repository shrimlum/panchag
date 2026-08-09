package eclipse_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestFindRuns(t *testing.T) {
	svc := &eclipse.Service{Eph: fake.New()}
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: from, To: from.AddDate(0, 0, 60), Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
}
