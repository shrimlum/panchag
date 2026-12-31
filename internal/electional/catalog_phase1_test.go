package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestCatalogEngagementPhase1Gates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("engagement")
	if !ok {
		t.Fatal("engagement missing")
	}
	if !r.ForbidPitruPaksha || !r.ForbidEclipseSutak {
		t.Fatalf("pitru=%v eclipse=%v", r.ForbidPitruPaksha, r.ForbidEclipseSutak)
	}
	if r.ForbidYogaQuality != "inauspicious" || len(r.ForbidKaranas) != 1 || r.ForbidKaranas[0] != "Vishti" {
		t.Fatalf("window gates yoga=%q karanas=%v", r.ForbidYogaQuality, r.ForbidKaranas)
	}
	if len(r.ForbidLagnaSigns) != 3 {
		t.Fatalf("lagna=%v", r.ForbidLagnaSigns)
	}
}

func TestCatalogMundanPhase1Gates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("mundan")
	if !ok {
		t.Fatal("mundan missing")
	}
	if r.MinWindowMinutes != 48 || !r.ForbidAdhika || !r.ForbidPitruPaksha {
		t.Fatalf("mundan=%+v", r)
	}
	if len(r.AllowTithis) < 5 || len(r.ForbidNakshatras) != 5 {
		t.Fatalf("allow_tithis=%v forbid_nakshatras=%v", r.AllowTithis, r.ForbidNakshatras)
	}
}

func TestCatalogRitualHygieneGates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"start_pooja", "hom_havan", "diksha"} {
		r, ok := cat.Get(id)
		if !ok {
			t.Fatalf("%s missing", id)
		}
		if !r.ForbidPitruPaksha || !r.ForbidEclipseSutak || r.ForbidYogaQuality != "inauspicious" {
			t.Fatalf("%s gates=%+v", id, r)
		}
		if r.MinWindowMinutes != 48 {
			t.Fatalf("%s min_window=%d", id, r.MinWindowMinutes)
		}
	}
}

func TestCatalogAnnaprashanPhase1Gates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("annaprashan")
	if !ok {
		t.Fatal("annaprashan missing")
	}
	if !r.ForbidAdhika || !r.ForbidPitruPaksha || !r.ForbidEclipseSutak {
		t.Fatalf("annaprashan=%+v", r)
	}
	if len(r.AllowTithis) == 0 || len(r.AllowNakshatras) == 0 {
		t.Fatalf("allow lists missing")
	}
}

func TestCatalogNamkaranPhase1Gates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("namkaran")
	if !ok {
		t.Fatal("namkaran missing")
	}
	if !r.ForbidPitruPaksha || !r.ForbidEclipseSutak {
		t.Fatalf("namkaran=%+v", r)
	}
}
