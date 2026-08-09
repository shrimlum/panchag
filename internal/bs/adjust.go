package bs

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const (
	SchemeCivil = "nepali_civil_table" // NPNS-aligned / public civil month lengths
)

// MonthAdjustment is civil − astro days for one month (NPNS-style collective tweak).
type MonthAdjustment struct {
	Year   int `json:"year"`
	Month  int `json:"month"` // 1–12
	Astro  int `json:"astro"`
	Civil  int `json:"civil"`
	Delta  int `json:"delta"` // civil - astro; usually -1, 0, or +1
}

// YearAdjustment is the 12 month deltas for one BS year.
type YearAdjustment struct {
	Year             int    `json:"year"`
	Deltas           [12]int `json:"deltas"` // index 0 = Baisakh
	AstroYearLength  int    `json:"astro_year_length"`
	CivilYearLength  int    `json:"civil_year_length"`
	YearLengthDelta  int    `json:"year_length_delta"`
}

// AdjustmentBook is the learned civil-vs-astro pattern set.
type AdjustmentBook struct {
	Scheme      string            `json:"scheme"`
	Description string            `json:"description,omitempty"`
	AstroSource string            `json:"astro_source,omitempty"`
	CivilSource string            `json:"civil_source,omitempty"`
	Years       []YearAdjustment  `json:"years"`
	Months      []MonthAdjustment `json:"months_nonzero,omitempty"` // only Δ≠0 for study
}

// ComputeAdjustments builds civil−astro month deltas for overlapping years.
func ComputeAdjustments(astro, civil *Calendar) *AdjustmentBook {
	book := &AdjustmentBook{
		Scheme:      "civil_minus_astro",
		Description: "Month-length adjustments: civil (NPNS-aligned tables) minus astronomical sankranti generation. Use to study collective border-day tweaks.",
	}
	for yStr, civilMonths := range civil.Years {
		astroMonths, ok := astro.Years[yStr]
		if !ok || len(civilMonths) != 12 || len(astroMonths) != 12 {
			continue
		}
		year, err := strconv.Atoi(yStr)
		if err != nil {
			continue
		}
		var ya YearAdjustment
		ya.Year = year
		astroSum, civilSum := 0, 0
		for m := 0; m < 12; m++ {
			d := civilMonths[m] - astroMonths[m]
			ya.Deltas[m] = d
			astroSum += astroMonths[m]
			civilSum += civilMonths[m]
			if d != 0 {
				book.Months = append(book.Months, MonthAdjustment{
					Year: year, Month: m + 1,
					Astro: astroMonths[m], Civil: civilMonths[m], Delta: d,
				})
			}
		}
		ya.AstroYearLength = astroSum
		ya.CivilYearLength = civilSum
		ya.YearLengthDelta = civilSum - astroSum
		book.Years = append(book.Years, ya)
	}
	// Stable order by year
	sortYearAdjustments(book.Years)
	sortMonthAdjustments(book.Months)
	return book
}

func sortYearAdjustments(a []YearAdjustment) {
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if a[j].Year < a[i].Year {
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}

func sortMonthAdjustments(a []MonthAdjustment) {
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if a[j].Year < a[i].Year || (a[j].Year == a[i].Year && a[j].Month < a[i].Month) {
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}

// ApplyAdjustments returns a new calendar = astro month lengths + deltas (missing years skipped).
// This is the hook for “once we understand the pattern, adjust ourselves.”
func ApplyAdjustments(astro *Calendar, book *AdjustmentBook) (*Calendar, error) {
	if astro == nil || book == nil {
		return nil, fmt.Errorf("bs: nil astro or adjustment book")
	}
	byYear := map[int][12]int{}
	for _, ya := range book.Years {
		byYear[ya.Year] = ya.Deltas
	}
	out := &Calendar{
		Scheme:      SchemeCivil,
		Description: "Astro calendar with civil−astro adjustments applied",
		Location:    astro.Location,
		Ayanamsa:    astro.Ayanamsa,
		EpochAD:     astro.EpochAD,
		EpochBSYear: astro.EpochBSYear,
		Years:       map[string][]int{},
	}
	for yStr, months := range astro.Years {
		year, err := strconv.Atoi(yStr)
		if err != nil || len(months) != 12 {
			continue
		}
		deltas, ok := byYear[year]
		cp := make([]int, 12)
		copy(cp, months)
		if ok {
			for m := 0; m < 12; m++ {
				cp[m] += deltas[m]
				if cp[m] < 28 || cp[m] > 33 {
					return nil, fmt.Errorf("bs: adjusted length %d for %d-%02d out of range", cp[m], year, m+1)
				}
			}
		}
		out.Years[yStr] = cp
	}
	return out, nil
}

// WriteAdjustmentBookJSON writes the adjustment book for pattern study.
func WriteAdjustmentBookJSON(path string, book *AdjustmentBook) error {
	b, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// LoadAdjustmentBookJSON loads a previously written adjustment book.
func LoadAdjustmentBookJSON(path string) (*AdjustmentBook, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var book AdjustmentBook
	if err := json.Unmarshal(raw, &book); err != nil {
		return nil, err
	}
	return &book, nil
}

// SummaryStats returns counts useful for understanding NPNS-style tweaks.
func (b *AdjustmentBook) SummaryStats() (years, nonzeroMonths, plus1, minus1, other int) {
	years = len(b.Years)
	for _, m := range b.Months {
		nonzeroMonths++
		switch m.Delta {
		case 1:
			plus1++
		case -1:
			minus1++
		default:
			other++
		}
	}
	return
}
