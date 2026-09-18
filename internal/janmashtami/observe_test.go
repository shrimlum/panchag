package janmashtami_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/janmashtami"
)

func TestObservesSmartaJayantiYoga(t *testing.T) {
	if !janmashtami.ObservesSmarta(23, 4, 22, 3, 24, 5) {
		t.Fatal("sole Ashtami+Rohini Nishita should observe")
	}
	if janmashtami.ObservesSmarta(22, 4, 21, 3, 23, 4) {
		t.Fatal("Saptami Nishita is not Smarta Janmashtami")
	}
}

func TestObservesSmartaPrefersRohiniAmongAshtamiNights(t *testing.T) {
	if janmashtami.ObservesSmarta(23, 3, 22, 3, 23, 4) {
		t.Fatal("should defer to Ashtami+Rohini Nishita night")
	}
	if !janmashtami.ObservesSmarta(23, 4, 22, 3, 23, 3) {
		t.Fatal("should take Ashtami+Rohini tonight")
	}
}

func TestObservesSmartaPuurvaWhenNoRohini(t *testing.T) {
	// Two bare Ashtami Nishita nights → first night only.
	if !janmashtami.ObservesSmarta(23, 3, 22, 2, 23, 3) {
		t.Fatal("first bare Ashtami Nishita should observe")
	}
	if janmashtami.ObservesSmarta(23, 3, 23, 3, 24, 5) {
		t.Fatal("second bare Ashtami Nishita should defer")
	}
}

func TestObservesSmartaKeepsBareAshtamiWhenNextIsRohiniOnly(t *testing.T) {
	// Ashtami-only Nishita; next night Rohini without Ashtami → still observe Ashtami night.
	if !janmashtami.ObservesSmarta(23, 3, 22, 2, 24, 4) {
		t.Fatal("bare Ashtami Nishita should observe (no pull to Rohini-only night)")
	}
	if janmashtami.ObservesSmarta(24, 4, 23, 3, 25, 5) {
		t.Fatal("Rohini without Ashtami is not Smarta Janmashtami")
	}
}

func TestNishitaCoverPrefersAshtamiInWindow(t *testing.T) {
	tithi, nak := janmashtami.NishitaCover(22, 2, 23, 2)
	if tithi != 23 || nak != 2 {
		t.Fatalf("got %d/%d want Ashtami from midpoint", tithi, nak)
	}
	tithi, nak = janmashtami.NishitaCover(23, 5, 24, 5)
	if tithi != 23 || nak != 5 {
		t.Fatalf("got %d/%d want Ashtami from start", tithi, nak)
	}
	tithi, nak = janmashtami.NishitaCover(23, 3, 23, 4)
	if tithi != 23 || nak != 4 {
		t.Fatalf("got %d/%d want Rohini from mid while Ashtami", tithi, nak)
	}
}

func TestObservesVaishnavaRejectsSaptamiSunrise(t *testing.T) {
	if janmashtami.ObservesVaishnava(22) {
		t.Fatal("must not accept Saptami civil date")
	}
	if !janmashtami.ObservesVaishnava(23) {
		t.Fatal("Ashtami sunrise should observe")
	}
	if janmashtami.ObservesVaishnava(24) {
		t.Fatal("Navami sunrise is not Vaishnava Janmashtami")
	}
}
