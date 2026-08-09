package bs_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestLoadDefaultCivil(t *testing.T) {
	root := repoRoot(t)
	svc, err := bs.LoadDefault(root)
	if err != nil {
		t.Fatal(err)
	}
	cal := svc.Calendar()
	if cal == nil || cal.Scheme != bs.SchemeCivil {
		t.Fatalf("scheme=%v want %s", cal, bs.SchemeCivil)
	}
	ad := time.Date(2024, 1, 27, 0, 0, 0, 0, time.UTC)
	d, err := svc.FromAD(ad)
	if err != nil {
		t.Fatal(err)
	}
	if d.Scheme != bs.SchemeCivil || d.Year < 2080 {
		t.Fatalf("FromAD=%+v", d)
	}
	back, err := svc.ToAD(d)
	if err != nil {
		t.Fatal(err)
	}
	if back.Format("2006-01-02") != "2024-01-27" {
		t.Fatalf("round-trip %s", back.Format("2006-01-02"))
	}
	if svc.Adjustments() == nil {
		t.Fatal("expected adjustments when generated calendar present")
	}
	if len(svc.Adjustments().Months) == 0 {
		t.Fatal("expected some nonzero civil−astro months")
	}
	if svc.AstroCalendar() == nil {
		t.Fatal("expected astro calendar when generated file present")
	}
}
