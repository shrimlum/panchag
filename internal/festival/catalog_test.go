package festival_test

import (
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestTSVRoundTrip(t *testing.T) {
	src, err := festival.Load(festival.DefaultRulesPath(rulesDir(t)))
	if err != nil {
		t.Fatal(err)
	}
	if len(src.Rules) < 7 {
		t.Fatalf("rules=%d", len(src.Rules))
	}

	dir := t.TempDir()
	tsvPath := filepath.Join(dir, "festivals.tsv")
	if err := festival.WriteTSV(tsvPath, src); err != nil {
		t.Fatal(err)
	}

	fromTSV, err := festival.Load(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromTSV.Rules) != len(src.Rules) {
		t.Fatalf("src=%d tsv=%d", len(src.Rules), len(fromTSV.Rules))
	}
	m := fromTSV.MatchDay(festival.DayAngas{TithiNumber: 11})
	if len(m) != 1 || m[0].ID != "ekadashi-shukla" {
		t.Fatalf("tsv match %+v", m)
	}

	picked := festival.DefaultRulesPath(dir)
	if picked != tsvPath {
		t.Fatalf("DefaultRulesPath=%s want %s", picked, tsvPath)
	}
}
