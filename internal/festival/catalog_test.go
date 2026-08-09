package festival_test

import (
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestTSVAndSQLiteRoundTrip(t *testing.T) {
	src, err := festival.LoadDir(rulesDir(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(src.Rules) < 7 {
		t.Fatalf("rules=%d", len(src.Rules))
	}

	dir := t.TempDir()
	tsvPath := filepath.Join(dir, "festivals.tsv")
	dbPath := filepath.Join(dir, "festivals.db")
	if err := festival.WriteTSV(tsvPath, src); err != nil {
		t.Fatal(err)
	}
	if err := festival.WriteSQLite(dbPath, src); err != nil {
		t.Fatal(err)
	}

	fromTSV, err := festival.Load(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	fromDB, err := festival.Load(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromTSV.Rules) != len(src.Rules) || len(fromDB.Rules) != len(src.Rules) {
		t.Fatalf("src=%d tsv=%d db=%d", len(src.Rules), len(fromTSV.Rules), len(fromDB.Rules))
	}
	m := fromTSV.MatchDay(festival.DayAngas{TithiNumber: 11})
	if len(m) != 1 || m[0].ID != "ekadashi-shukla" {
		t.Fatalf("tsv match %+v", m)
	}
	m = fromDB.MatchDay(festival.DayAngas{TithiNumber: 26})
	if len(m) != 1 || m[0].ID != "ekadashi-krishna" {
		t.Fatalf("db match %+v", m)
	}

	picked := festival.DefaultRulesPath(dir)
	if picked != tsvPath {
		t.Fatalf("DefaultRulesPath=%s want %s", picked, tsvPath)
	}
}
