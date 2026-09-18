package festival

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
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

func mapHeader(header []string) (map[string]int, error) {
	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[strings.TrimSpace(strings.ToLower(h))] = i
	}
	if _, ok := idx["id"]; !ok {
		return nil, fmt.Errorf("festival tsv: missing id column")
	}
	return idx, nil
}

func cell(idx map[string]int, row []string, key string) string {
	i, ok := idx[key]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func ruleFromRow(idx map[string]int, row []string) (Rule, error) {
	monthNum, err := atoiDefault(cell(idx, row, "month_number"), 0)
	if err != nil {
		return Rule{}, fmt.Errorf("month_number: %w", err)
	}
	angaNum, err := atoiDefault(cell(idx, row, "anga_number"), 0)
	if err != nil {
		return Rule{}, fmt.Errorf("anga_number: %w", err)
	}
	offset, err := atoiDefault(cell(idx, row, "offset"), 0)
	if err != nil {
		return Rule{}, fmt.Errorf("offset: %w", err)
	}
	r := Rule{
		ID:   cell(idx, row, "id"),
		Tags: splitTags(cell(idx, row, "tags")),
		Timing: Timing{
			MonthType:           cell(idx, row, "month_type"),
			MonthNumber:         monthNum,
			AngaType:            cell(idx, row, "anga_type"),
			AngaNumber:          angaNum,
			Kaala:               cell(idx, row, "kaala"),
			KaalaFallbacks:      splitTags(cell(idx, row, "kaala_fallbacks")),
			Priority:            cell(idx, row, "priority"),
			AdhikaMaasaHandling: cell(idx, row, "adhika_maasa_handling"),
			AnchorFestivalID:    cell(idx, row, "anchor_festival_id"),
			Offset:              offset,
		},
		Names:       map[string][]string{},
		Description: map[string]string{},
	}
	if en := cell(idx, row, "name_en"); en != "" {
		r.Names["en"] = []string{en}
	}
	if sa := cell(idx, row, "name_sa"); sa != "" {
		r.Names["sa"] = []string{sa}
	}
	if d := cell(idx, row, "description_en"); d != "" {
		r.Description["en"] = d
	}
	return r, nil
}

func rowFromRule(r Rule) []string {
	nameEn, nameSa := "", ""
	if r.Names != nil {
		if v := r.Names["en"]; len(v) > 0 {
			nameEn = v[0]
		}
		if v := r.Names["sa"]; len(v) > 0 {
			nameSa = v[0]
		}
	}
	desc := ""
	if r.Description != nil {
		desc = r.Description["en"]
	}
	return []string{
		r.ID,
		nameEn,
		nameSa,
		strings.Join(r.Tags, "|"),
		r.Timing.MonthType,
		strconv.Itoa(r.Timing.MonthNumber),
		r.Timing.AngaType,
		strconv.Itoa(r.Timing.AngaNumber),
		r.Timing.Kaala,
		strings.Join(r.Timing.KaalaFallbacks, "|"),
		r.Timing.Priority,
		r.Timing.AdhikaMaasaHandling,
		r.Timing.AnchorFestivalID,
		strconv.Itoa(r.Timing.Offset),
		desc,
	}
}

func splitTags(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '|' || r == ',' || r == ';'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func atoiDefault(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	return strconv.Atoi(s)
}

func isBlankRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
