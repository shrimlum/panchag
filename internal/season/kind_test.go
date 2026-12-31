package season

import "testing"

func TestAllKinds(t *testing.T) {
	kinds := AllKinds()
	if len(kinds) != 4 {
		t.Fatalf("len=%d", len(kinds))
	}
	want := []struct {
		kind Kind
		lon  float64
		en   string
	}{
		{KindVernalEquinox, 0, "Vernal Equinox"},
		{KindSummerSolstice, 90, "Summer Solstice"},
		{KindAutumnalEquinox, 180, "Autumnal Equinox"},
		{KindWinterSolstice, 270, "Winter Solstice"},
	}
	for i, w := range want {
		if kinds[i] != w.kind {
			t.Fatalf("[%d] kind=%s want %s", i, kinds[i], w.kind)
		}
		if TargetLongitude(w.kind) != w.lon {
			t.Fatalf("%s lon=%v", w.kind, TargetLongitude(w.kind))
		}
		en, ne := Names(w.kind)
		if en != w.en || ne == "" {
			t.Fatalf("%s names en=%q ne=%q", w.kind, en, ne)
		}
	}
}

func TestTargetLongitudeUnknown(t *testing.T) {
	if TargetLongitude(Kind("nope")) != -1 {
		t.Fatal("expected -1 for unknown")
	}
}
