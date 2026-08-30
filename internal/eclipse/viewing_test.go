package eclipse_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/eclipse"
)

func TestMoonSignAt(t *testing.T) {
	ms := eclipse.MoonSignAt(45.5) // Taurus
	if ms.Number != 2 || ms.Name != "Taurus" {
		t.Fatalf("%+v", ms)
	}
	if ms.NameEN != "Vrishabha" || ms.NameNE != "वृषभ" {
		t.Fatalf("bilingual names: %+v", ms)
	}
	ms = eclipse.MoonSignAt(0)
	if ms.Number != 1 || ms.Name != "Aries" {
		t.Fatalf("%+v", ms)
	}
	if ms.NameNE != "मेष" {
		t.Fatalf("name_ne=%q", ms.NameNE)
	}
}

func TestComputeViewingSolar(t *testing.T) {
	v := eclipse.ComputeViewing(eclipse.KindSolar, true, true)
	if v.Scheme != eclipse.SchemeDrikCommon || v.Allowed || v.Favourable {
		t.Fatalf("%+v", v)
	}
	if v.Note == "" {
		t.Fatal("expected note")
	}
}

func TestComputeViewingLunarWithLocation(t *testing.T) {
	v := eclipse.ComputeViewing(eclipse.KindLunar, true, true)
	if !v.Allowed || !v.Favourable {
		t.Fatalf("%+v", v)
	}
	v = eclipse.ComputeViewing(eclipse.KindLunar, true, false)
	if !v.Allowed || v.Favourable {
		t.Fatalf("%+v", v)
	}
}

func TestComputeViewingLunarNoLocation(t *testing.T) {
	v := eclipse.ComputeViewing(eclipse.KindLunar, false, false)
	if !v.Allowed || !v.Favourable {
		t.Fatalf("%+v", v)
	}
}
