package domain_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
)

func TestFormatCoord6RoundsAndCollides(t *testing.T) {
	a := domain.FormatCoord6(27.7172001)
	b := domain.FormatCoord6(27.7172004)
	if a != b {
		t.Fatalf("%q vs %q", a, b)
	}
	if a != "27.717200" {
		t.Fatalf("got %q", a)
	}
}
