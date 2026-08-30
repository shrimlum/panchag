//go:build cgo && swiss

package eclipse_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestFindSwissLunarRashiImpactsAug2026(t *testing.T) {
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
		Location: &domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var lunar *eclipse.Eclipse
	for i := range evs {
		if evs[i].Kind == eclipse.KindLunar {
			lunar = &evs[i]
			break
		}
	}
	if lunar == nil {
		t.Fatal("expected lunar eclipse in Aug 2026 window")
	}
	if lunar.MoonSign == nil || lunar.MoonSign.Number != 11 {
		t.Fatalf("moon_sign=%+v want Aquarius 11", lunar.MoonSign)
	}
	if lunar.MoonNakshatra == nil || lunar.MoonNakshatra.Number != 24 {
		t.Fatalf("moon_nakshatra=%+v want Shatabhisha 24", lunar.MoonNakshatra)
	}
	if lunar.RashiImpacts == nil || len(lunar.RashiImpacts.Signs) != 12 {
		t.Fatalf("rashi_impacts=%+v", lunar.RashiImpacts)
	}
	if len(lunar.RashiImpacts.BeneficialMoonSigns) != 2 {
		t.Fatalf("beneficial=%v", lunar.RashiImpacts.BeneficialMoonSigns)
	}
	if lunar.Viewing == nil || !lunar.Viewing.Allowed {
		t.Fatalf("viewing=%+v", lunar.Viewing)
	}
}
