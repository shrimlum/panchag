package bs

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// FilePayload is the on-disk JSON shape for generated + reference calendars.
type FilePayload struct {
	Scheme      string `json:"scheme,omitempty"`
	Description string `json:"description,omitempty"`
	Location    string `json:"location,omitempty"`
	Ayanamsa    string `json:"ayanamsa,omitempty"`
	EpochAD     string `json:"epoch_ad,omitempty"`
	EpochBSYear int    `json:"epoch_bs_year,omitempty"`
	GeneratedAt string `json:"generated_at,omitempty"`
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
