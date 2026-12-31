package festival

import (
	"fmt"
	"strconv"
	"strings"
)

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
