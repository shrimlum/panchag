// Command bs-adjustments writes civil−astro month deltas for pattern study.
package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/bs"
)

func main() {
	astroPath := flag.String("astro", filepath.Join("data", "bs", "generated", "calendar-data.json"), "generated astronomy calendar")
	civilPath := flag.String("civil", filepath.Join("data", "bs", "reference", "calendar-data.json"), "civil / NPNS-aligned tables")
	out := flag.String("out", filepath.Join("data", "bs", "adjustments.json"), "output adjustment book")
	flag.Parse()

	astro, err := bs.LoadCalendarJSON(*astroPath)
	if err != nil {
		log.Fatal(err)
	}
	civil, err := bs.LoadCalendarJSON(*civilPath)
	if err != nil {
		log.Fatal(err)
	}
	book := bs.ComputeAdjustments(astro, civil)
	book.AstroSource = *astroPath
	book.CivilSource = *civilPath
	if err := bs.WriteAdjustmentBookJSON(*out, book); err != nil {
		log.Fatal(err)
	}
	y, nz, p, m, o := book.SummaryStats()
	fmt.Printf("wrote %s\n  years=%d nonzero_months=%d delta+1=%d delta-1=%d other=%d\n",
		*out, y, nz, p, m, o)
}
