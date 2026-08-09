// Command bs-verify compares generated BS month lengths to reference tables.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

func main() {
	genPath := flag.String("generated", filepath.Join("data", "bs", "generated", "calendar-data.json"), "generated calendar")
	refPath := flag.String("reference", filepath.Join("data", "bs", "reference", "calendar-data.json"), "reference calendar")
	minPct := flag.Float64("min-pct", 90, "minimum match percent to exit 0")
	flag.Parse()

	gen, err := bs.LoadCalendarJSON(*genPath)
	if err != nil {
		log.Fatal(err)
	}
	ref, err := bs.LoadCalendarJSON(*refPath)
	if err != nil {
		log.Fatal(err)
	}
	matches, compared, diffs := bs.CompareMonthLengths(gen, ref)
	fmt.Println(bs.FormatDiffReport(matches, compared, diffs))

	// Day-label agreement on a recent window (faster than full range).
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	day := bs.CompareDayLabels(gen, ref, from, to)
	fmt.Println(bs.FormatDayAgreement(day))

	if compared == 0 {
		os.Exit(2)
	}
	pct := 100 * float64(matches) / float64(compared)
	if pct < *minPct {
		log.Fatalf("match rate %.2f%% below min %.2f%%", pct, *minPct)
	}
}
