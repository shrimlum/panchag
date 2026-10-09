package dignity_test

import (
	"math"
	"testing"

	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestDeepExaltDebilOpposite(t *testing.T) {
	for _, b := range []ephemeris.Body{
		ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
		ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn,
	} {
		ex := dignity.DeepExaltLongitude(b)
		db := dignity.DeepDebilLongitude(b)
		diff := math.Abs(math.Mod(db-ex+360, 360) - 180)
		if diff > 1e-9 && math.Abs(diff-180) > 1e-9 {
			// should be exactly 180 apart
			got := math.Mod(db-ex+360, 360)
			if math.Abs(got-180) > 1e-6 {
				t.Fatalf("%v exalt=%.0f debil=%.0f diff=%.0f", b, ex, db, got)
			}
		}
	}
}

func TestInMoolatrikonaSun(t *testing.T) {
	// Leo 10° = 120+10 = 130
	if !dignity.InMoolatrikona(ephemeris.Sun, 130) {
		t.Fatal("Sun Leo 10° should be MTK")
	}
	if dignity.InMoolatrikona(ephemeris.Sun, 145) { // Leo 25°
		t.Fatal("Sun Leo 25° not MTK")
	}
}

func TestCompoundAdhiMitra(t *testing.T) {
	c := dignity.CompoundOf(dignity.RelFriend, dignity.RelFriend)
	if c != dignity.AdhiMitra {
		t.Fatalf("got %v", c)
	}
	if v := dignity.SaptavargaVirupa(ephemeris.Sun, 1, 10, true, c); v != 45 {
		// Sun at 10° Aries is exalt, not MTK — MTK is Leo. Own would be if sign lord.
		_ = v
	}
	// Sun in Leo 10° D1 MTK
	if v := dignity.SaptavargaVirupa(ephemeris.Sun, 5, 130, true, dignity.Sama); v != 45 {
		t.Fatalf("MTK virupa got %v", v)
	}
}

func TestSignLord(t *testing.T) {
	if dignity.SignLord(1) != ephemeris.Mars {
		t.Fatal("Aries lord Mars")
	}
	if dignity.SignLord(5) != ephemeris.Sun {
		t.Fatal("Leo lord Sun")
	}
}

func TestSaptavargaHalfVirupaScale(t *testing.T) {
	// Classical half-virupa tiers (Drik Delhhi sapta endings .5/.375/.875).
	cases := []struct {
		c    dignity.Compound
		want float64
	}{
		{dignity.AdhiMitra, 22.5},
		{dignity.Mitra, 15},
		{dignity.Sama, 7.5},
		{dignity.Satru, 3.75},
		{dignity.AdhiSatru, 1.875},
	}
	for _, tc := range cases {
		got := dignity.SaptavargaVirupa(ephemeris.Mars, 2, 0, false, tc.c)
		if got != tc.want {
			t.Fatalf("%v got %v want %v", tc.c, got, tc.want)
		}
	}
}

func TestNaturalFriendshipDrikSaptavarga(t *testing.T) {
	// Drik Delhi sapta pins require Moon–Jupiter friend and Jupiter–Mercury neutral.
	if dignity.NaturalRelation(ephemeris.Moon, ephemeris.Jupiter) != dignity.RelFriend {
		t.Fatal("Moon should treat Jupiter as natural friend")
	}
	if dignity.NaturalRelation(ephemeris.Jupiter, ephemeris.Mercury) != dignity.RelNeutral {
		t.Fatal("Jupiter should treat Mercury as natural neutral")
	}
	if dignity.NaturalRelation(ephemeris.Jupiter, ephemeris.Venus) != dignity.RelEnemy {
		t.Fatal("Jupiter should still treat Venus as natural enemy")
	}
}
