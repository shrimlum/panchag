// Command festivals-import-adyatithi merges supported adyatithi TOML into a TSV catalog
// (existing TSV ids win). Relative and description_only rules are skipped.
//
//	go run ./cmd/festivals-import-adyatithi -adyatithi /path/to/adyatithi -out data/festivals/festivals.tsv
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/festival/adyimport"
)

func main() {
	ady := flag.String("adyatithi", "", "path to adyatithi checkout (required)")
	out := flag.String("out", filepath.Join("data", "festivals", "festivals.tsv"), "output TSV (merged)")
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

	all, err := adyimport.LoadDir(*ady)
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
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "%v\n", err)
	os.Exit(1)
}
