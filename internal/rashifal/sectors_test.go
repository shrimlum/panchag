package rashifal

import "testing"

func TestSectorCatalogHouse5(t *testing.T) {
	s := sectorByHouse(5)
	if s.ID != "creativity" || s.LabelEN != "Creativity & romance" {
		t.Fatalf("%+v", s)
	}
	if s.LabelNE == "" {
		t.Fatal("missing NE label")
	}
}

func TestClassifySectorsJupiterPositive(t *testing.T) {
	houses := map[string]int{"jupiter": 5, "saturn": 3, "rahu": 4, "moon": 2}
	sec := ClassifySectors(houses, false)
	if len(sec.Positive) != 1 || sec.Positive[0].Reason != "jupiter_5" || sec.Positive[0].ID != "creativity" {
		t.Fatalf("positive=%+v", sec.Positive)
	}
	if len(sec.Cautious) != 0 {
		t.Fatalf("cautious=%+v", sec.Cautious)
	}
}

func TestClassifySectorsSaturnCautious(t *testing.T) {
	houses := map[string]int{"jupiter": 1, "saturn": 8, "rahu": 4, "moon": 2}
	sec := ClassifySectors(houses, false)
	if len(sec.Cautious) != 1 || sec.Cautious[0].Reason != "saturn_8" || sec.Cautious[0].ID != "obstacles" {
		t.Fatalf("cautious=%+v", sec.Cautious)
	}
}

func TestClassifySectorsChandraBalamSelf(t *testing.T) {
	houses := map[string]int{"jupiter": 1, "saturn": 3, "rahu": 4, "moon": 1}
	sec := ClassifySectors(houses, true)
	if len(sec.Positive) != 1 || sec.Positive[0].Reason != "chandra_balam" || sec.Positive[0].ID != "self" {
		t.Fatalf("positive=%+v", sec.Positive)
	}
}

func TestClassifySectorsCautiousWinsConflict(t *testing.T) {
	// Defensive: mark house 1 as both via chandra and saturn.
	houses := map[string]int{"jupiter": 3, "saturn": 1, "rahu": 4, "moon": 1}
	sec := ClassifySectors(houses, true)
	for _, p := range sec.Positive {
		if p.House == 1 {
			t.Fatalf("house 1 should not stay positive when cautious: %+v", sec)
		}
	}
	found := false
	for _, c := range sec.Cautious {
		if c.House == 1 && c.Reason == "saturn_1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected saturn_1 cautious: %+v", sec.Cautious)
	}
}

func TestAggregateSectorsMinDays(t *testing.T) {
	a := ClassifySectors(map[string]int{"jupiter": 5, "saturn": 3, "rahu": 4}, true)
	b := ClassifySectors(map[string]int{"jupiter": 5, "saturn": 3, "rahu": 4}, true)
	c := ClassifySectors(map[string]int{"jupiter": 1, "saturn": 8, "rahu": 4}, false) // jupiter_5 absent; saturn_8 once
	out := AggregateSectors([]Sectors{a, b, c}, 2)
	if len(out.Positive) != 2 { // chandra_balam + jupiter_5 on 2 days
		// chandra on a,b only → kept; jupiter_5 on a,b → kept
		t.Fatalf("positive=%+v", out.Positive)
	}
	if len(out.Cautious) != 0 { // saturn_8 only once
		t.Fatalf("cautious=%+v", out.Cautious)
	}
}
