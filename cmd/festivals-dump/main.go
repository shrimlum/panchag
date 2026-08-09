// Command festivals-dump converts festival rules between TOML dir, TSV, and SQLite.
//
//	go run ./cmd/festivals-dump -in data/festivals -tsv data/festivals/festivals.tsv -db data/festivals/festivals.db
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/festival"
)

func main() {
	in := flag.String("in", filepath.Join("data", "festivals"), "input: TOML dir, .tsv, or .db")
	tsvOut := flag.String("tsv", filepath.Join("data", "festivals", "festivals.tsv"), "output TSV path (empty to skip)")
	dbOut := flag.String("db", filepath.Join("data", "festivals", "festivals.db"), "output SQLite path (empty to skip)")
	flag.Parse()

	col, err := festival.Load(*in)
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
	if *dbOut != "" {
		if err := os.MkdirAll(filepath.Dir(*dbOut), 0o755); err != nil {
			fatal(err)
		}
		_ = os.Remove(*dbOut)
		if err := festival.WriteSQLite(*dbOut, col); err != nil {
			fatal(err)
		}
		fmt.Printf("wrote %s\n", *dbOut)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "%v\n", err)
	os.Exit(1)
}
