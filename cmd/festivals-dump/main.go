// Command festivals-dump converts festival rules between TOML dir and TSV.
//
//	go run ./cmd/festivals-dump -in data/festivals/festivals.tsv -tsv data/festivals/festivals.tsv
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
	in := flag.String("in", filepath.Join("data", "festivals", "festivals.tsv"), "input: TOML dir or .tsv")
	tsvOut := flag.String("tsv", filepath.Join("data", "festivals", "festivals.tsv"), "output TSV path (empty to skip)")
	flag.Parse()

	var col *festival.Collection
	var err error
	st, statErr := os.Stat(*in)
	if statErr == nil && st.IsDir() {
		col, err = adyimport.LoadDir(*in)
	} else {
		col, err = festival.Load(*in)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "load %s: %v\n", *in, err)
		os.Exit(1)
	}
	fmt.Printf("loaded %d rules from %s\n", len(col.Rules), *in)

	if *tsvOut != "" {
		if err := os.MkdirAll(filepath.Dir(*tsvOut), 0o755); err != nil {
			fatal(err)
		}
		if err := festival.WriteTSV(*tsvOut, col); err != nil {
			fatal(err)
		}
		fmt.Printf("wrote %s\n", *tsvOut)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "%v\n", err)
	os.Exit(1)
}
