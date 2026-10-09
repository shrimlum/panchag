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
	// Ashtami-only Nishita; next night Rohini without Ashtami → still observe Ashtami night
	// when this civil day's sunrise is already Ashtami (KTM 2028-style).
	if !janmashtami.ObservesSmarta(23, 3, 22, 2, 24, 4) {
		t.Fatal("bare Ashtami Nishita should observe (no pull to Rohini-only night)")
	}
	if janmashtami.ObservesSmarta(24, 4, 23, 3, 25, 5) {
		t.Fatal("Rohini without Ashtami is not Smarta Janmashtami")
	}
}

func TestObservesSmartaDefersBareAshtamiOnSaptamiSunrise(t *testing.T) {
	// KTM/CHI 2027: Jayanti exists next day but misses Nishita → single Udaya date.
	if !janmashtami.ShouldDeferBareAshtamiNishita(
		/*sunrise*/ janmashtami.KrishnaSaptami,
		/*nextSunrise*/ janmashtami.KrishnaAshtami,
		/*nishita*/ janmashtami.KrishnaAshtami, 3,
		/*nextNishita*/ 24, janmashtami.RohiniNakshatra,
		true,
	) {
		t.Fatal("bare Ashtami after Saptami sunrise should defer when Jayanti exists")
	}
	// CHI 2017/2022/2025: Rohini starts only after Ashtami ends ("without Rohini") → keep.
	if janmashtami.ShouldDeferBareAshtamiNishita(
		janmashtami.KrishnaSaptami, janmashtami.KrishnaAshtami,
		janmashtami.KrishnaAshtami, 3, 24, janmashtami.RohiniNakshatra,
		false,
	) {
		t.Fatal("must not defer when Jayanti yoga never occurs")
	}
	// KTM 2028: sunrise already Ashtami → do not defer.
	if janmashtami.ShouldDeferBareAshtamiNishita(
		janmashtami.KrishnaAshtami, janmashtami.KrishnaAshtami,
		janmashtami.KrishnaAshtami, 3, 24, janmashtami.RohiniNakshatra,
		true,
	) {
		t.Fatal("bare Ashtami with Ashtami sunrise must not defer")
	}
}

func TestObservesSmartaUdayaJoinWhenJayantiMissesNishita(t *testing.T) {
	// Civil day of Udaya Ashtami after a deferred bare-Ashtami Nishita (Drik 2027 single date).
	if !janmashtami.ObservesSmartaUdayaJoin(
		janmashtami.KrishnaAshtami,
		/*prevSunrise*/ janmashtami.KrishnaSaptami,
		/*prevNishita*/ janmashtami.KrishnaAshtami, 3,
		/*nishita*/ 24, janmashtami.RohiniNakshatra,
		true,
	) {
		t.Fatal("Udaya Ashtami day should take Smarta when prior Nishita was deferred")
	}
	// CHI 2017: no Jayanti → prior bare Ashtami kept → no Udaya join.
	if janmashtami.ObservesSmartaUdayaJoin(
		janmashtami.KrishnaAshtami,
		janmashtami.KrishnaSaptami,
		janmashtami.KrishnaAshtami, 3,
		24, janmashtami.RohiniNakshatra,
		false,
	) {
		t.Fatal("must not Udaya-join when Jayanti never exists")
	}
	// CHI 2028: prior bare Ashtami kept (next Nishita not Rohini) → no Udaya join.
	if janmashtami.ObservesSmartaUdayaJoin(
		janmashtami.KrishnaAshtami,
		janmashtami.KrishnaSaptami,
		janmashtami.KrishnaAshtami, 3,
		24, 5, // Navami, not Rohini
		true,
	) {
		t.Fatal("must not Udaya-join when prior bare Ashtami was kept")
	}
	if janmashtami.ObservesSmartaUdayaJoin(
		janmashtami.KrishnaAshtami,
		janmashtami.KrishnaAshtami,
		janmashtami.KrishnaAshtami, 3,
		24, janmashtami.RohiniNakshatra,
		true,
	) {
		t.Fatal("must not Udaya-join when prior sunrise already kept Smarta")
	}
}

func TestJayantiYogaAt(t *testing.T) {
	if !janmashtami.JayantiYogaAt(23, 4) {
		t.Fatal("Ashtami+Rohini sample is Jayanti")
	}
	if janmashtami.JayantiYogaAt(23, 3, 24, 4) {
		t.Fatal("disjoint Ashtami and Rohini samples are not Jayanti")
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
