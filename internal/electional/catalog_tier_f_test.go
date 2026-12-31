package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestCatalogTierFBusinessAndApplication(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"application_submit", "business_start", "business_meeting", "new_job", "contract_signing"} {
		r, ok := cat.Get(id)
		if !ok {
			t.Fatalf("%s missing", id)
		}
		if !r.ForbidPitruPaksha || !r.ForbidEclipseSutak {
			t.Fatalf("%s pitru/eclipse=%v/%v", id, r.ForbidPitruPaksha, r.ForbidEclipseSutak)
		}
		if len(r.ForbidTithis) < 3 || len(r.BoostTithis) == 0 || len(r.BoostWeekdays) == 0 {
			t.Fatalf("%s forbid_tithis=%v boost_tithis=%v boost_wd=%v", id, r.ForbidTithis, r.BoostTithis, r.BoostWeekdays)
		}
	}
}

func TestCatalogShivaPoojaBoostWeekdays(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("shiva_pooja")
	if !ok {
		t.Fatal("missing")
	}
	if len(r.BoostWeekdays) != 2 || r.BoostWeekdays[0] != 1 {
		t.Fatalf("boost weekdays=%v", r.BoostWeekdays)
	}
	if len(r.ForbidTithis) < 3 {
		t.Fatalf("forbid tithis=%v", r.ForbidTithis)
	}
}
