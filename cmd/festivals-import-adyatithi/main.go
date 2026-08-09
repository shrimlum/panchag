// Command festivals-import-adyatithi merges supported adyatithi TOML rules into a TSV catalog.
//
// Only lunar_month (or empty) with anga tithi|nakshatra|yoga and kaala sunrise/nishita/empty
// are imported. Relative rules (anchor_festival_id) and description_only are skipped.
// Existing TSV ids win (not overwritten).
//
//	go run ./cmd/festivals-import-adyatithi -adyatithi /path/to/adyatithi -out data/festivals/festivals.tsv
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/festival"
)

func main() {
	ady := flag.String("adyatithi", "", "path to adyatithi checkout (required)")
	out := flag.String("out", filepath.Join("data", "festivals", "festivals.tsv"), "output TSV (merged)")
	dbOut := flag.String("db", filepath.Join("data", "festivals", "festivals.db"), "output SQLite (empty to skip)")
	flag.Parse()
	if *ady == "" {
		fmt.Fprintln(os.Stderr, "usage: festivals-import-adyatithi -adyatithi /path/to/adyatithi")
		os.Exit(2)
	}

	base := festival.NewCollection()
	if st, err := os.Stat(*out); err == nil && !st.IsDir() {
		loaded, err := festival.LoadTSV(*out)
		if err != nil {
			fatal(err)
		}
		base = loaded
	}

	all, err := festival.LoadDir(*ady)
	if err != nil {
		fatal(err)
	}
	imported, skipped := 0, 0
	for _, r := range all.Rules {
		if !festival.SupportedForImport(r) {
			skipped++
			continue
		}
		if _, exists := base.Get(r.ID); exists {
			skipped++
			continue
		}
		if err := base.Add(r); err != nil {
			fatal(err)
		}
		imported++
	}
	fmt.Printf("imported %d new rules (%d skipped unsupported/dup); catalog=%d\n", imported, skipped, len(base.Rules))

	if err := festival.WriteTSV(*out, base); err != nil {
		fatal(err)
	}
	fmt.Printf("wrote %s\n", *out)
	if *dbOut != "" {
		_ = os.Remove(*dbOut)
		if err := festival.WriteSQLite(*dbOut, base); err != nil {
			fatal(err)
		}
		fmt.Printf("wrote %s\n", *dbOut)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "%v\n", err)
	os.Exit(1)
}
