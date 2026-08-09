package dignity_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestDignityTable(t *testing.T) {
	if dignity.Of(ephemeris.Sun, 1) != dignity.Exalted {
		t.Fatal("sun exalted aries")
	}
	if dignity.Of(ephemeris.Sun, 7) != dignity.Debilitated {
		t.Fatal("sun debilitated libra")
	}
	if dignity.Of(ephemeris.Sun, 5) != dignity.Own {
		t.Fatal("sun own leo")
	}
}
