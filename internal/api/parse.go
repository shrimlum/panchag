package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

type locQuery struct {
	Location domain.Location
	Date     time.Time
	Ayanamsa ephemeris.Ayanamsa
}

// nowFn is the clock for default civil dates (tests override).
var nowFn = time.Now

// civilTodayInTimezone returns the civil Y-M-D in tz as UTC midnight (cache-key stable).
func civilTodayInTimezone(tz string, now time.Time) (time.Time, error) {
	if tz == "" {
		tz = "UTC"
	}
	loc, err := domain.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC), nil
}

func defaultCivilDate(tz string) (time.Time, error) {
	return civilTodayInTimezone(tz, nowFn())
}

func validateTimezone(tz string) error {
	if _, err := domain.LoadLocation(tz); err != nil {
		return errString("invalid timezone")
	}
	return nil
}

type kundaliBody struct {
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	Alt           float64 `json:"alt"`
	Tz            string  `json:"tz"`
	BirthTime     string  `json:"birth_time"` // RFC3339
	Ayanamsa      string  `json:"ayanamsa"`
	At            string  `json:"at"` // optional RFC3339 for dasha
	IncludeVargas bool    `json:"include_vargas"`
	IncludeDasha  bool    `json:"include_dasha"`
}

type errString string

func (e errString) Error() string { return string(e) }

func parseLocQuery(r *http.Request) (locQuery, error) {
	q := r.URL.Query()
	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		return locQuery{}, errString("lat required (float)")
	}
	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil {
		return locQuery{}, errString("lon required (float)")
	}
	tz := q.Get("tz")
	if tz == "" {
		tz = "UTC"
	}
	if err := validateTimezone(tz); err != nil {
		return locQuery{}, err
	}
	dateStr := q.Get("date")
	var date time.Time
	if dateStr == "" {
		date, err = defaultCivilDate(tz)
		if err != nil {
			return locQuery{}, err
		}
	} else {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return locQuery{}, errString("date must be YYYY-MM-DD")
		}
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		return locQuery{}, errString("unsupported ayanamsa")
	}
	alt, _ := strconv.ParseFloat(q.Get("alt"), 64)
	loc := domain.Location{Latitude: lat, Longitude: lon, Altitude: alt, Timezone: tz}
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return locQuery{}, err
	}
	return locQuery{
		Location: loc,
		Date:     date,
		Ayanamsa: aya,
	}, nil
}

// parseGregorianYear reads year (1..9999) from the query string.
func parseGregorianYear(r *http.Request) (int, error) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1 || year > 9999 {
		return 0, errString("year required (1-9999)")
	}
	return year, nil
}

// parseGregorianYearMonth reads year (1..9999) and month=1..12 from the query string.
func parseGregorianYearMonth(r *http.Request) (year int, month time.Month, err error) {
	year, err = parseGregorianYear(r)
	if err != nil {
		return 0, 0, err
	}
	m, err := strconv.Atoi(r.URL.Query().Get("month"))
	if err != nil || m < 1 || m > 12 {
		return 0, 0, errString("month required (1-12)")
	}
	return year, time.Month(m), nil
}

// parseBSYear reads a Bikram Sambat year with request-level sanity bounds 1..9999.
func parseBSYear(r *http.Request) (int, error) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1 || year > 9999 {
		return 0, errString("year=BS_YEAR required (1-9999)")
	}
	return year, nil
}

// parseOptionalAt parses body.At as RFC3339 when set; empty returns zero time.
func parseOptionalAt(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, errString("at must be RFC3339")
	}
	return at, nil
}

func validateDateRange(from, to time.Time, maxDays int) error {
	if to.Before(from) {
		return errString("to must be on or after from")
	}
	if maxDays <= 0 {
		maxDays = 366
	}
	// Inclusive calendar span: from..to counts as (to-from)+1 days.
	span := int(to.Sub(from).Hours()/24) + 1
	if span > maxDays {
		return errString("date range exceeds maximum of " + strconv.Itoa(maxDays) + " days")
	}
	return nil
}
