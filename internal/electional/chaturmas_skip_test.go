package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestMarriageFebruarySkipsChaturmasScan(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	counter := &countingPanchang{inner: stubPanchang{byDate: map[string]*panchang.DailyResult{}}}
	svc.Panchang = counter
	_, err := svc.For(context.Background(), electional.ForRequest{
		Location: domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC),
		Purpose:  "marriage",
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if counter.calls > 2 {
		t.Fatalf("Daily calls=%d; February marriage should skip the Chaturmas year scan", counter.calls)
	}
}
