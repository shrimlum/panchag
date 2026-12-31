package eclipse_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/eclipse"
)

func TestComputeRashiImpactsAquariusEclipse(t *testing.T) {
	// Eclipse Moon in Aquarius (11): same sign highly activated; trines Gemini(3) Libra(7).
	imp := eclipse.ComputeRashiImpacts(11, 24, 5)
	if len(imp.Signs) != 12 {
		t.Fatalf("signs=%d", len(imp.Signs))
	}
	if imp.Scheme != "eclipse_rasi_nakshatra_v1" {
		t.Fatalf("scheme=%q", imp.Scheme)
	}
	bySign := map[int]eclipse.RashiImpactEntry{}
	for _, s := range imp.Signs {
		bySign[s.MoonSign] = s
	}
	if bySign[11].Impact != eclipse.ImpactHighlyActivated || bySign[11].Relationship != eclipse.RelSame {
		t.Fatalf("Aquarius %+v", bySign[11])
	}
	if bySign[5].Impact != eclipse.ImpactHighlyActivated || bySign[5].Relationship != eclipse.RelOpposite {
		t.Fatalf("Leo opposite %+v", bySign[5])
	}
	if bySign[3].Impact != eclipse.ImpactBeneficial {
		t.Fatalf("Gemini trine %+v", bySign[3])
	}
	if bySign[7].Impact != eclipse.ImpactBeneficial {
		t.Fatalf("Libra trine %+v", bySign[7])
	}
	wantBeneficial := []int{3, 7}
	if len(imp.BeneficialMoonSigns) != len(wantBeneficial) {
		t.Fatalf("beneficial=%v want %v", imp.BeneficialMoonSigns, wantBeneficial)
	}
}

func TestComputeRashiImpactsInvalidMoonSign(t *testing.T) {
	imp := eclipse.ComputeRashiImpacts(0, 0, 0)
	if len(imp.Signs) != 0 {
		t.Fatalf("expected empty signs")
	}
}

func TestNakshatraAt(t *testing.T) {
	// Shatabhisha spans ~306.67°–320° sidereal (approx); 310° → nakshatra 24.
	n := eclipse.NakshatraAt(310)
	if n.Number != 24 || n.Name != "Shatabhisha" {
		t.Fatalf("%+v", n)
	}
}
