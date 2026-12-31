package shadbala_test

import (
	"math"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestAyanaVirupaSunUnreduced(t *testing.T) {
	// Drik Delhi Sun Ayana ~107 with decl ≈ +18.8° using (24+decl)*(60/24).
	got := shadbala.AyanaVirupa(ephemeris.Sun, 18.804)
	if math.Abs(got-107.01) > 0.5 {
		t.Fatalf("sun ayana got %.2f want ~107", got)
	}
}

func TestAyanaVirupaMoonScaled(t *testing.T) {
	// Deep southern decl: (24+decl)<15 → supplement → (24+|decl|)×60/48.
	got := shadbala.AyanaVirupa(ephemeris.Moon, -22.816)
	want := (24 + 22.816) * (60.0 / 48.0)
	if math.Abs(got-want) > 0.05 {
		t.Fatalf("moon ayana got %.2f want %.2f", got, want)
	}
}

func TestHoraUnequalDayPartMoon(t *testing.T) {
	// Tuesday sunrise→sunset divided into 12 day horas; 10:30 falls in Moon hora.
	// Approximate: sunrise 0.25 JD past midnight-ish — use relative offsets.
	sunrise := 1000.0
	sunset := sunrise + 13.5/24 // ~13.5h day
	next := sunset + 10.5/24
	// 5.1h after sunrise ≈ hora index 4 of 12 (Moon on Tuesday).
	jd := sunrise + 5.1/24
	got := shadbala.HoraVirupa(ephemeris.Moon, jd, sunrise, sunset, next, time.Tuesday)
	if got != 60 {
		t.Fatalf("moon hora got %.0f want 60", got)
	}
	if g := shadbala.HoraVirupa(ephemeris.Mars, jd, sunrise, sunset, next, time.Tuesday); g != 0 {
		t.Fatalf("mars should not own this hora, got %.0f", g)
	}
}

func TestAbdaMasaFromWeekdayLords(t *testing.T) {
	// Drik Delhi: Moon Abda 15, Mars Masa 30.
	if g := shadbala.AbdaVirupaFromLord(ephemeris.Moon, time.Monday); g != 15 {
		t.Fatalf("abda moon monday got %.0f", g)
	}
	if g := shadbala.AbdaVirupaFromLord(ephemeris.Sun, time.Monday); g != 0 {
		t.Fatalf("abda sun monday got %.0f", g)
	}
	if g := shadbala.MasaVirupaFromLord(ephemeris.Mars, time.Tuesday); g != 30 {
		t.Fatalf("masa mars tuesday got %.0f", g)
	}
}

func TestTribhagaJupiterAlwaysDay(t *testing.T) {
	// Drik: Mercury is NOT always 60; Jupiter is always 60 (plus part lord).
	sunrise, sunset, next := 1000.0, 1000.5, 1001.0
	jdMid := sunrise + (sunset-sunrise)*0.5 // Sun's third
	if g := shadbala.TribhagaVirupa(ephemeris.Jupiter, jdMid, sunrise, sunset, next); g != 60 {
		t.Fatalf("jupiter tribhaga got %.0f want 60", g)
	}
	if g := shadbala.TribhagaVirupa(ephemeris.Sun, jdMid, sunrise, sunset, next); g != 60 {
		t.Fatalf("sun tribhaga (part lord) got %.0f want 60", g)
	}
	if g := shadbala.TribhagaVirupa(ephemeris.Mercury, jdMid, sunrise, sunset, next); g != 0 {
		t.Fatalf("mercury tribhaga got %.0f want 0 (not always-on)", g)
	}
}

func TestVaraMarsTuesday(t *testing.T) {
	if g := shadbala.VaraVirupa(ephemeris.Mars, time.Tuesday); g != 45 {
		t.Fatalf("vara mars tuesday got %.0f", g)
	}
}
