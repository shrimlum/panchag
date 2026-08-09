// Package bs implements Nepali solar Bikram Sambat conversion.
//
// Default conversion uses civil (NPNS-aligned) month-length tables.
// Astronomy generation (sankranti) and civil−astro adjustments remain for study
// and a future self-tuning path. Runtime conversion does not call ephemeris.
package bs

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	SchemeGenerated = "nepali_solar_generated"

	// Epoch: BS 2000 Baisakh 1 = AD 1943-04-14 (common open-data / NPNS-aligned anchor).
	epochBSYear  = 2000
	epochADYear  = 1943
	epochADMonth = time.April
	epochADDay   = 14
)

var monthNamesEN = [...]string{
	"", "Baisakh", "Jestha", "Ashadh", "Shrawan", "Bhadra", "Ashwin",
	"Kartik", "Mangsir", "Poush", "Magh", "Falgun", "Chaitra",
}

var monthNamesNP = [...]string{
	"", "बैशाख", "जेष्ठ", "आषाढ", "श्रावण", "भाद्र", "आश्विन",
	"कार्तिक", "मंसिर", "पौष", "माघ", "फाल्गुन", "चैत्र",
}

// Date is a Bikram Sambat civil date.
type Date struct {
	Year   int    `json:"year"`
	Month  int    `json:"month"` // 1–12 Baisakh…Chaitra
	Day    int    `json:"day"`
	NameEN string `json:"name_en,omitempty"`
	NameNP string `json:"name_np,omitempty"`
	Scheme string `json:"scheme"`
}

// Calendar holds per-year month lengths and conversion metadata.
type Calendar struct {
	Scheme      string           `json:"scheme"`
	Description string           `json:"description,omitempty"`
	Location    string           `json:"location,omitempty"`
	Ayanamsa    string           `json:"ayanamsa,omitempty"`
	EpochAD     string           `json:"epoch_ad"` // YYYY-MM-DD = BS epoch year Baisakh 1
	EpochBSYear int              `json:"epoch_bs_year"`
	Years       map[string][]int `json:"years"` // "2080": [31,32,...]
}

// FilePayload is the on-disk JSON shape for generated + reference calendars.
type FilePayload struct {
	Scheme      string           `json:"scheme,omitempty"`
	Description string           `json:"description,omitempty"`
	Location    string           `json:"location,omitempty"`
	Ayanamsa    string           `json:"ayanamsa,omitempty"`
	EpochAD     string           `json:"epoch_ad,omitempty"`
	EpochBSYear int              `json:"epoch_bs_year,omitempty"`
	GeneratedAt string           `json:"generated_at,omitempty"`
	// Years are also accepted as top-level numeric keys (sonill style).
}

// LoadCalendarJSON loads either our generated envelope or a flat year-map JSON
// (sonill-style with optional $schema/description keys ignored).
func LoadCalendarJSON(path string) (*Calendar, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseCalendarJSON(raw)
}

// ParseCalendarJSON parses calendar JSON bytes.
// Unlabeled flat year-maps (sonill / NPNS reference style) default to SchemeCivil;
// unlabeled envelopes with a nested "years" object default to SchemeGenerated.
func ParseCalendarJSON(raw []byte) (*Calendar, error) {
	var generic map[string]json.RawMessage
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	cal := &Calendar{
		EpochAD:     fmt.Sprintf("%04d-%02d-%02d", epochADYear, int(epochADMonth), epochADDay),
		EpochBSYear: epochBSYear,
		Years:       map[string][]int{},
	}
	schemeInFile := false
	if v, ok := generic["scheme"]; ok {
		schemeInFile = true
		_ = json.Unmarshal(v, &cal.Scheme)
	}
	if v, ok := generic["description"]; ok {
		_ = json.Unmarshal(v, &cal.Description)
	}
	if v, ok := generic["location"]; ok {
		_ = json.Unmarshal(v, &cal.Location)
	}
	if v, ok := generic["ayanamsa"]; ok {
		_ = json.Unmarshal(v, &cal.Ayanamsa)
	}
	if v, ok := generic["epoch_ad"]; ok {
		_ = json.Unmarshal(v, &cal.EpochAD)
	}
	if v, ok := generic["epoch_bs_year"]; ok {
		_ = json.Unmarshal(v, &cal.EpochBSYear)
	}
	flatYears := false
	if v, ok := generic["years"]; ok {
		var years map[string][]int
		if err := json.Unmarshal(v, &years); err != nil {
			return nil, err
		}
		cal.Years = years
	} else {
		flatYears = true
		for k, v := range generic {
			if k == "" || k[0] == '$' {
				continue
			}
			if _, err := strconv.Atoi(k); err != nil {
				continue
			}
			var days []int
			if err := json.Unmarshal(v, &days); err != nil {
				continue
			}
			if len(days) == 12 {
				cal.Years[k] = days
			}
		}
	}
	if !schemeInFile || cal.Scheme == "" {
		if flatYears {
			cal.Scheme = SchemeCivil
		} else {
			cal.Scheme = SchemeGenerated
		}
	}
	if len(cal.Years) == 0 {
		return nil, fmt.Errorf("bs: no year month-length data in calendar JSON")
	}
	if cal.EpochBSYear == 0 {
		cal.EpochBSYear = epochBSYear
	}
	if cal.EpochAD == "" {
		cal.EpochAD = fmt.Sprintf("%04d-%02d-%02d", epochADYear, int(epochADMonth), epochADDay)
	}
	return cal, nil
}

func (c *Calendar) epochTime() (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", c.EpochAD, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("bs: bad epoch_ad %q: %w", c.EpochAD, err)
	}
	return t, nil
}

func (c *Calendar) daysInYear(bsYear int) (int, error) {
	m, ok := c.Years[strconv.Itoa(bsYear)]
	if !ok || len(m) != 12 {
		return 0, fmt.Errorf("%w: year %d", ErrOutOfRange, bsYear)
	}
	n := 0
	for _, d := range m {
		n += d
	}
	return n, nil
}

func (c *Calendar) daysInMonth(bsYear, month int) (int, error) {
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("%w: month %d", ErrOutOfRange, month)
	}
	m, ok := c.Years[strconv.Itoa(bsYear)]
	if !ok || len(m) != 12 {
		return 0, fmt.Errorf("%w: year %d", ErrOutOfRange, bsYear)
	}
	return m[month-1], nil
}

// MinMaxYear returns the inclusive BS year range present in the calendar.
func (c *Calendar) MinMaxYear() (min, max int) {
	min = 1 << 30
	max = 0
	for k := range c.Years {
		y, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		if y < min {
			min = y
		}
		if y > max {
			max = y
		}
	}
	return min, max
}

// FromAD converts a Gregorian civil date (Y-M-D, timezone ignored) to BS.
func (c *Calendar) FromAD(ad time.Time) (Date, error) {
	epoch, err := c.epochTime()
	if err != nil {
		return Date{}, err
	}
	ad = time.Date(ad.Year(), ad.Month(), ad.Day(), 0, 0, 0, 0, time.UTC)
	if ad.Before(epoch) {
		return Date{}, fmt.Errorf("%w: date %s before epoch %s", ErrOutOfRange, ad.Format("2006-01-02"), c.EpochAD)
	}
	days := int(ad.Sub(epoch).Hours() / 24)
	year := c.EpochBSYear
	for {
		yl, err := c.daysInYear(year)
		if err != nil {
			return Date{}, err
		}
		if days < yl {
			break
		}
		days -= yl
		year++
	}
	month := 1
	for month <= 12 {
		ml, err := c.daysInMonth(year, month)
		if err != nil {
			return Date{}, err
		}
		if days < ml {
			return Date{
				Year: year, Month: month, Day: days + 1,
				NameEN: monthNamesEN[month], NameNP: monthNamesNP[month],
				Scheme: c.Scheme,
			}, nil
		}
		days -= ml
		month++
	}
	return Date{}, fmt.Errorf("%w: FromAD overflow for %s", ErrOutOfRange, ad.Format("2006-01-02"))
}

// ToAD converts a BS date to Gregorian (UTC midnight civil date).
func (c *Calendar) ToAD(bs Date) (time.Time, error) {
	epoch, err := c.epochTime()
	if err != nil {
		return time.Time{}, err
	}
	if bs.Year < c.EpochBSYear {
		return time.Time{}, fmt.Errorf("%w: year %d before epoch %d", ErrOutOfRange, bs.Year, c.EpochBSYear)
	}
	days := 0
	for y := c.EpochBSYear; y < bs.Year; y++ {
		yl, err := c.daysInYear(y)
		if err != nil {
			return time.Time{}, err
		}
		days += yl
	}
	for m := 1; m < bs.Month; m++ {
		ml, err := c.daysInMonth(bs.Year, m)
		if err != nil {
			return time.Time{}, err
		}
		days += ml
	}
	ml, err := c.daysInMonth(bs.Year, bs.Month)
	if err != nil {
		return time.Time{}, err
	}
	if bs.Day < 1 || bs.Day > ml {
		return time.Time{}, fmt.Errorf("%w: day %d invalid for %d-%02d (max %d)", ErrOutOfRange, bs.Day, bs.Year, bs.Month, ml)
	}
	days += bs.Day - 1
	return epoch.AddDate(0, 0, days), nil
}

// WriteCalendarJSON writes the calendar in generated envelope form.
func WriteCalendarJSON(path string, cal *Calendar) error {
	type out struct {
		Scheme      string           `json:"scheme"`
		Description string           `json:"description,omitempty"`
		Location    string           `json:"location,omitempty"`
		Ayanamsa    string           `json:"ayanamsa,omitempty"`
		EpochAD     string           `json:"epoch_ad"`
		EpochBSYear int              `json:"epoch_bs_year"`
		GeneratedAt string           `json:"generated_at,omitempty"`
		Years       map[string][]int `json:"years"`
	}
	payload := out{
		Scheme:      cal.Scheme,
		Description: cal.Description,
		Location:    cal.Location,
		Ayanamsa:    cal.Ayanamsa,
		EpochAD:     cal.EpochAD,
		EpochBSYear: cal.EpochBSYear,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Years:       cal.Years,
	}
	if payload.Scheme == "" {
		payload.Scheme = SchemeGenerated
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}
