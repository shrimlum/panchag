package bs_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestRoundTripReference(t *testing.T) {
	cal, err := bs.LoadCalendarJSON("../../data/bs/reference/calendar-data.json")
	if err != nil {
		t.Fatal(err)
	}
	if cal.Scheme != bs.SchemeCivil {
		t.Fatalf("scheme=%q want %s (flat reference must not default to generated)", cal.Scheme, bs.SchemeCivil)
	}
	// Round-trip a mid-range civil date through the reference month lengths.
	ad := time.Date(2024, 1, 27, 0, 0, 0, 0, time.UTC)
	got, err := cal.FromAD(ad)
	if err != nil {
		t.Fatal(err)
	}
	if got.Scheme != bs.SchemeCivil {
		t.Fatalf("FromAD scheme=%q", got.Scheme)
	}
	back, err := cal.ToAD(got)
	if err != nil {
		t.Fatal(err)
	}
	if back.Format("2006-01-02") != "2024-01-27" {
		t.Fatalf("ToAD got %s from %+v", back.Format("2006-01-02"), got)
	}
	// Epoch itself is BS 2000-01-01.
	ep, err := cal.FromAD(time.Date(1943, 4, 14, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if ep.Year != 2000 || ep.Month != 1 || ep.Day != 1 {
		t.Fatalf("epoch FromAD got %+v want 2000-01-01", ep)
	}
}

func TestParseSchemeDefaults(t *testing.T) {
	civil, err := bs.ParseCalendarJSON([]byte(`{"2000":[31,31,32,31,31,31,30,29,30,29,30,30]}`))
	if err != nil {
		t.Fatal(err)
	}
	if civil.Scheme != bs.SchemeCivil {
		t.Fatalf("flat unlabeled → %q want civil", civil.Scheme)
	}
	gen, err := bs.ParseCalendarJSON([]byte(`{"years":{"2000":[31,31,32,31,31,31,30,29,30,29,30,30]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if gen.Scheme != bs.SchemeGenerated {
		t.Fatalf("envelope unlabeled → %q want generated", gen.Scheme)
	}
	explicit, err := bs.ParseCalendarJSON([]byte(`{"scheme":"nepali_solar_generated","2000":[31,31,32,31,31,31,30,29,30,29,30,30]}`))
	if err != nil {
		t.Fatal(err)
	}
	if explicit.Scheme != bs.SchemeGenerated {
		t.Fatalf("explicit scheme ignored: %q", explicit.Scheme)
	}
}

func TestCompareIdentical(t *testing.T) {
	cal, err := bs.LoadCalendarJSON("../../data/bs/reference/calendar-data.json")
	if err != nil {
		t.Fatal(err)
	}
	m, c, diffs := bs.CompareMonthLengths(cal, cal)
	if m != c || len(diffs) != 0 {
		t.Fatalf("match=%d compared=%d diffs=%v", m, c, diffs)
	}
}
