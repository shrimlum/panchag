package festival

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// TSV columns for the flat festival catalog.
var tsvHeader = []string{
	"id",
	"name_en",
	"name_sa",
	"tags",
	"month_type",
	"month_number",
	"anga_type",
	"anga_number",
	"kaala",
	"kaala_fallbacks",
	"priority",
	"adhika_maasa_handling",
	"anchor_festival_id",
	"offset",
	"description_en",
}

// LoadTSV loads a tab-separated festival catalog.
func LoadTSV(path string) (*Collection, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return ReadTSV(f, path)
}

// ReadTSV parses TSV from r. source is recorded on each rule.
func ReadTSV(r io.Reader, source string) (*Collection, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("festival tsv: %w", err)
	}
	if len(rows) == 0 {
		return newCollection(), nil
	}
	colIdx, err := mapHeader(rows[0])
	if err != nil {
		return nil, err
	}
	c := newCollection()
	for i, row := range rows[1:] {
		if isBlankRow(row) {
			continue
		}
		r, err := ruleFromRow(colIdx, row)
		if err != nil {
			return nil, fmt.Errorf("festival tsv line %d: %w", i+2, err)
		}
		r.SourcePath = source
		if err := c.add(r); err != nil {
			return nil, fmt.Errorf("festival tsv line %d: %w", i+2, err)
		}
	}
	return c, nil
}

// WriteTSV writes the collection as TSV to path.
func WriteTSV(path string, c *Collection) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return WriteTSVTo(f, c)
}

// WriteTSVTo writes TSV to w.
func WriteTSVTo(w io.Writer, c *Collection) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	if err := cw.Write(tsvHeader); err != nil {
		return err
	}
	for _, r := range c.Rules {
		if err := cw.Write(rowFromRule(r)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
