package bs_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestYearADBounds2082(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	start, end, err := svc.YearADBounds(2082)
	if err != nil {
		t.Fatal(err)
	}
	if start.Format("2006-01-02") != "2025-04-14" {
		t.Fatalf("start=%s", start.Format("2006-01-02"))
	}
	if end.Format("2006-01-02") != "2026-04-13" {
		t.Fatalf("end=%s", end.Format("2006-01-02"))
	}
}
