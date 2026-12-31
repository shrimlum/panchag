package electional_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func purposesPath(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "electional", "purposes.tsv"))
}

func TestLoadPurposesCatalogExtended(t *testing.T) {
	c, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Rules) != 19 {
		t.Fatalf("rules=%d want 19", len(c.Rules))
	}
	marriage, ok := c.Get("marriage")
	if !ok || len(marriage.ForbidLunarMonths) != 3 || !marriage.ForbidAdhika || !marriage.ForbidPanchak {
		t.Fatalf("marriage gates=%+v", marriage)
	}
	if !marriage.ForbidChaturmas || !marriage.ForbidShukraCombust || marriage.MinWindowMinutes != 48 {
		t.Fatalf("marriage parity=%+v", marriage)
	}
	nam, ok := c.Get("namkaran")
	if !ok || nam.RequiredAnchor != "birth_date" || len(nam.AllowedLifeDays) != 2 {
		t.Fatalf("namkaran=%+v", nam)
	}
	if _, ok := c.Get("travel"); ok {
		t.Fatal("travel should be removed from catalog")
	}
}

func TestLoadPurposesBackwardCompat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "purposes.tsv")
	old := "id\tname_en\tprefer_choghadiya\tforbid_core\tforbid_vela\tforbid_ganda_mool\tforbid_vinchudo\trequire_panchaka_rahita\tboost_windows\tprefer_hora_lords\tprefer_lagna_signs\trequire_auspicious_tara\tdescription_en\n" +
		"travel\tTravel\tAmrit|Shubh|Labh\tRahu Kalam\ttrue\ttrue\tfalse\tfalse\tAbhijit\tMoon\t\tfalse\tOld row only\n"
	if err := os.WriteFile(path, []byte(old), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := electional.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := c.Get("travel")
	if !ok || r.Description != "Old row only" || len(r.Tags) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCatalogList(t *testing.T) {
	c, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	list := c.List()
	if len(list) != len(c.Rules) {
		t.Fatalf("list=%d rules=%d", len(list), len(c.Rules))
	}
	var nam *electional.PurposeSummary
	for i := range list {
		if list[i].ID == "namkaran" {
			nam = &list[i]
			break
		}
	}
	if nam == nil || len(nam.RequiredParams) == 0 || !strings.Contains(nam.RequiredParams[0], "birth_date") {
		t.Fatalf("namkaran list=%+v", nam)
	}
}
