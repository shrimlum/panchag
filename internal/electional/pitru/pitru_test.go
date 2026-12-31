package pitru_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional/pitru"
)

func TestInBhadrapadaKrishna(t *testing.T) {
	t.Parallel()
	if !pitru.InBhadrapadaKrishna(6, "Krishna") {
		t.Fatal("expected true")
	}
	if pitru.InBhadrapadaKrishna(6, "Shukla") {
		t.Fatal("expected false")
	}
	if pitru.InBhadrapadaKrishna(4, "Krishna") {
		t.Fatal("expected false")
	}
}
