package festival_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestLoadTSVErrors(t *testing.T) {
	dir := t.TempDir()
	badHeader := filepath.Join(dir, "bad.tsv")
	if err := os.WriteFile(badHeader, []byte("name_en\tfoo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := festival.LoadTSV(badHeader); err == nil {
		t.Fatal("expected missing id error")
	}

	dup := filepath.Join(dir, "dup.tsv")
	body := "id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en\n" +
		"a\tA\t\t\tlunar_month\t0\ttithi\t1\t\t\t\t\t0\t\n" +
		"a\tA2\t\t\tlunar_month\t0\ttithi\t2\t\t\t\t\t0\t\n"
	if err := os.WriteFile(dup, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := festival.LoadTSV(dup); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestTSVIdentityRoundTrip(t *testing.T) {
	src := loadCatalog(t)
	dir := t.TempDir()
	tsv := filepath.Join(dir, "festivals.tsv")
	if err := festival.WriteTSV(tsv, src); err != nil {
		t.Fatal(err)
	}
	fromTSV, err := festival.LoadTSV(tsv)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromTSV.Rules) != len(src.Rules) {
		t.Fatalf("tsv=%d src=%d", len(fromTSV.Rules), len(src.Rules))
	}
	for _, r := range src.Rules {
		got, ok := fromTSV.Get(r.ID)
		if !ok {
			t.Fatalf("missing %s", r.ID)
		}
		if got.Timing.AngaNumber != r.Timing.AngaNumber || got.DisplayName() != r.DisplayName() {
			t.Fatalf("%s: got %+v want %+v", r.ID, got, r)
		}
	}
}
