// Command bs-generate builds data/bs/generated/calendar-data.json from sankranti.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/sankranti"
)

func main() {
	from := flag.Int("from", 2070, "first BS year")
	to := flag.Int("to", 2085, "last BS year inclusive")
	out := flag.String("out", filepath.Join("data", "bs", "generated", "calendar-data.json"), "output JSON path")
	flag.Parse()

	eph, backend, err := openEph()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = eph.Close() }()
	log.Printf("ephemeris=%s generating BS %d–%d → %s", backend, *from, *to, *out)

	gen := &bs.Generator{
		Sankranti: &sankranti.Service{Eph: eph},
		Location:  bs.Kathmandu,
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	}
	cal, err := gen.GenerateRange(context.Background(), *from, *to)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := bs.WriteCalendarJSON(*out, cal); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s (%d years, epoch_ad=%s epoch_bs=%d)\n",
		*out, len(cal.Years), cal.EpochAD, cal.EpochBSYear)
}

func openEph() (ephemeris.Ephemeris, string, error) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		log.Printf("SE_EPHE_PATH unset; fake ephemeris cannot produce real BS years")
		return fake.New(), "fake", nil
	}
	e, err := swe.Open(path)
	if err != nil {
		return nil, "", err
	}
	return e, "swiss", nil
}
