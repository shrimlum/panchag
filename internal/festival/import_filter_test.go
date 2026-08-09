package festival_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestSupportedForImport(t *testing.T) {
	ok := festival.Rule{
		ID: "a",
		Timing: festival.Timing{
			MonthType: "lunar_month", AngaType: "tithi", AngaNumber: 9, Kaala: "सूर्योदयः",
		},
	}
	if !festival.SupportedForImport(ok) {
		t.Fatal("expected supported")
	}
	rel := ok
	rel.Timing.AnchorFestivalID = "x"
	if festival.SupportedForImport(rel) {
		t.Fatal("relative should be unsupported")
	}
	badKaala := ok
	badKaala.Timing.Kaala = "अपराह्णः"
	if festival.SupportedForImport(badKaala) {
		t.Fatal("aparahna unsupported")
	}
	solar := ok
	solar.Timing.MonthType = "solar_sidereal_month"
	if festival.SupportedForImport(solar) {
		t.Fatal("solar unsupported for import filter")
	}
}

func TestImportAdyatithiMerge(t *testing.T) {
	dir := t.TempDir()
	ady := filepath.Join(dir, "ady")
	mustWrite(t, filepath.Join(ady, "lunar_month", "tithi", "01", "09", "rama.toml"), `
id = "ady-rama-navami"
tags = ["Annual"]
[timing]
month_type = "lunar_month"
month_number = 1
anga_type = "tithi"
anga_number = 9
kaala = "सूर्योदयः"
priority = "puurvaviddha"
[names]
en = ["Rama Navami Import"]
`)
	mustWrite(t, filepath.Join(ady, "lunar_month", "tithi", "01", "10", "aparahna.toml"), `
id = "ady-aparahna"
[timing]
month_type = "lunar_month"
month_number = 1
anga_type = "tithi"
anga_number = 10
kaala = "अपराह्णः"
[names]
en = ["Aparahna"]
`)
	outTSV := filepath.Join(dir, "festivals.tsv")
	// Seed existing id
	seed := festival.NewCollection()
	if err := seed.Add(festival.Rule{
		ID: "ady-rama-navami",
		Timing: festival.Timing{MonthType: "lunar_month", MonthNumber: 1, AngaType: "tithi", AngaNumber: 9, Kaala: "सूर्योदयः"},
		Names:  map[string][]string{"en": {"Existing"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := festival.WriteTSV(outTSV, seed); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "run", "./cmd/festivals-import-adyatithi",
		"-adyatithi", ady, "-out", outTSV, "-db", "")
	cmd.Dir = filepath.Clean(filepath.Join(rulesDir(t), "..", ".."))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	loaded, err := festival.LoadTSV(outTSV)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := loaded.Get("ady-rama-navami")
	if !ok || r.DisplayName() != "Existing" {
		t.Fatalf("existing id overwritten: %+v", r)
	}
	if _, ok := loaded.Get("ady-aparahna"); ok {
		t.Fatal("aparahna should not import")
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
