package bs_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestAdjustmentsRoundTrip(t *testing.T) {
	root := repoRoot(t)
	astro, err := bs.LoadCalendarJSON(bs.DefaultGeneratedPath(root))
	if err != nil {
		t.Skip(err)
	}
	civil, err := bs.LoadCalendarJSON(bs.DefaultCivilPath(root))
	if err != nil {
		t.Fatal(err)
	}
	book := bs.ComputeAdjustments(astro, civil)
	if len(book.Years) == 0 {
		t.Fatal("no overlapping years")
	}
	applied, err := bs.ApplyAdjustments(astro, book)
	if err != nil {
		t.Fatal(err)
	}
	// Applied astro+Δ should match civil month lengths on overlapping years.
	m, c, diffs := bs.CompareMonthLengths(applied, civil)
	if m != c || len(diffs) != 0 {
		t.Fatalf("after ApplyAdjustments match=%d/%d diffs=%d (first=%v)", m, c, len(diffs), diffs)
	}
	y, nonzero, plus, minus, other := book.SummaryStats()
	if y == 0 || nonzero == 0 {
		t.Fatalf("stats years=%d nonzero=%d +1=%d -1=%d other=%d", y, nonzero, plus, minus, other)
	}
	t.Logf("adjustment stats: years=%d nonzero_months=%d +1=%d -1=%d other=%d", y, nonzero, plus, minus, other)
}
