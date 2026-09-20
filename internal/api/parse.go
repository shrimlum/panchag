package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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

type matchBody struct {
	Boy  kundaliBody `json:"boy"`
	Girl kundaliBody `json:"girl"`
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

func parseBirthAngaQuery(r *http.Request) (nak, rashi int) {
	q := r.URL.Query()
	nak, _ = strconv.Atoi(q.Get("birth_nakshatra"))
	rashi, _ = strconv.Atoi(q.Get("birth_rashi"))
	return nak, rashi
}

func parseBirthDateQuery(r *http.Request) (time.Time, error) {
	s := strings.TrimSpace(r.URL.Query().Get("birth_date"))
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, errString("birth_date must be YYYY-MM-DD")
	}
	return t, nil
}

// parseOptionalLocQuery returns observer location when lat and lon are both present.
func parseOptionalLocQuery(r *http.Request) (*domain.Location, bool, error) {
	q := r.URL.Query()
	latStr := q.Get("lat")
	lonStr := q.Get("lon")
	if latStr == "" && lonStr == "" {
		return nil, false, nil
	}
	if latStr == "" || lonStr == "" {
		return nil, false, errString("lat and lon must be provided together")
	}
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return nil, false, errString("lat must be float")
	}
	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		return nil, false, errString("lon must be float")
	}
	tz := q.Get("tz")
	if tz == "" {
		tz = "UTC"
	}
	alt, _ := strconv.ParseFloat(q.Get("alt"), 64)
	loc := domain.Location{Latitude: lat, Longitude: lon, Altitude: alt, Timezone: tz}
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return nil, false, err
	}
	return &loc, true, nil
}

func parseBoolQuery(r *http.Request, key string) bool {
	v := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	return v == "1" || v == "true" || v == "yes"
}

// parseLimitQuery reads optional limit; zero defaultVal means caller applies its own default.
func parseLimitQuery(r *http.Request, min, max, defaultVal int) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return defaultVal, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		return 0, errString("limit out of range")
	}
	return n, nil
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

// parseDateRange reads required from/to query params (YYYY-MM-DD).
func parseDateRange(r *http.Request) (from, to time.Time, fromStr, toStr string, err error) {
	q := r.URL.Query()
	fromStr = q.Get("from")
	toStr = q.Get("to")
	if fromStr == "" || toStr == "" {
		return time.Time{}, time.Time{}, "", "", errString("from and to required (YYYY-MM-DD)")
	}
	from, err = time.Parse("2006-01-02", fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, "", "", errString("from must be YYYY-MM-DD")
	}
	to, err = time.Parse("2006-01-02", toStr)
	if err != nil {
		return time.Time{}, time.Time{}, "", "", errString("to must be YYYY-MM-DD")
	}
	return from, to, fromStr, toStr, nil
}

func parseAyanamsaQuery(r *http.Request) (ephemeris.Ayanamsa, error) {
	aya, err := ephemeris.ParseAyanamsa(r.URL.Query().Get("ayanamsa"))
	if err != nil {
		return 0, errString("unsupported ayanamsa")
	}
	return aya, nil
}

func decodeBirthBody(r *http.Request) (kundaliBody, time.Time, ephemeris.Ayanamsa, error) {
	var body kundaliBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return body, time.Time{}, 0, errString("invalid JSON body")
	}
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		return body, time.Time{}, 0, errString("birth_time must be RFC3339")
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		return body, time.Time{}, 0, errString("unsupported ayanamsa")
	}
	return body, bt, aya, nil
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
