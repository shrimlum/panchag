package bs

import (
	"fmt"
	"strconv"
)

// MonthDayCell is one civil BS day for a UI calendar grid.
type MonthDayCell struct {
	BS         Date   `json:"bs"`
	AD         string `json:"ad"` // YYYY-MM-DD
	Weekday    int    `json:"weekday"` // 0=Sunday … 6=Saturday (Go time.Weekday)
	WeekdayEN  string `json:"weekday_en"`
}

// MonthView is a full BS month grid for UI.
type MonthView struct {
	Scheme       string         `json:"scheme"`
	Source       string         `json:"source"` // civil | forecast (future)
	Year         int            `json:"year"`
	Month        int            `json:"month"`
	NameEN       string         `json:"name_en"`
	NameNP       string         `json:"name_np"`
	DaysInMonth  int            `json:"days_in_month"`
	Days         []MonthDayCell `json:"days"`
}

// YearMonthSummary is one month in a BS year overview.
type YearMonthSummary struct {
	Month       int    `json:"month"`
	NameEN      string `json:"name_en"`
	NameNP      string `json:"name_np"`
	DaysInMonth int    `json:"days_in_month"`
	StartAD     string `json:"start_ad"`
	EndAD       string `json:"end_ad"`
}

// YearView is a BS year overview for UI (month chips / year picker).
type YearView struct {
	Scheme string              `json:"scheme"`
	Source string              `json:"source"`
	Year   int                 `json:"year"`
	Months []YearMonthSummary  `json:"months"`
}

var weekdayEN = [...]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}

// MonthGrid builds a UI month payload for BS year/month (1–12 Baisakh…Chaitra).
func (s *Service) MonthGrid(year, month int) (*MonthView, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return nil, fmt.Errorf("bs: nil calendar")
	}
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("%w: month %d", ErrOutOfRange, month)
	}
	if _, ok := s.cal.Years[strconv.Itoa(year)]; !ok {
		return nil, fmt.Errorf("%w: year %d", ErrOutOfRange, year)
	}
	n, err := s.cal.daysInMonth(year, month)
	if err != nil {
		return nil, err
	}
	out := &MonthView{
		Scheme:      s.cal.Scheme,
		Source:      yearSourceLocked(s),
		Year:        year,
		Month:       month,
		NameEN:      monthNamesEN[month],
		NameNP:      monthNamesNP[month],
		DaysInMonth: n,
		Days:        make([]MonthDayCell, 0, n),
	}
	for d := 1; d <= n; d++ {
		ad, err := s.cal.ToAD(Date{Year: year, Month: month, Day: d})
		if err != nil {
			return nil, err
		}
		wd := int(ad.Weekday())
		out.Days = append(out.Days, MonthDayCell{
			BS: Date{
				Year: year, Month: month, Day: d,
				NameEN: monthNamesEN[month], NameNP: monthNamesNP[month],
				Scheme: s.cal.Scheme,
			},
			AD:        ad.Format("2006-01-02"),
			Weekday:   wd,
			WeekdayEN: weekdayEN[wd],
		})
	}
	return out, nil
}

// YearOverview builds a UI year payload (12 months with AD start/end).
func (s *Service) YearOverview(year int) (*YearView, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return nil, fmt.Errorf("bs: nil calendar")
	}
	if _, ok := s.cal.Years[strconv.Itoa(year)]; !ok {
		return nil, fmt.Errorf("%w: year %d", ErrOutOfRange, year)
	}
	out := &YearView{
		Scheme: s.cal.Scheme,
		Source: yearSourceLocked(s),
		Year:   year,
		Months: make([]YearMonthSummary, 0, 12),
	}
	for m := 1; m <= 12; m++ {
		n, err := s.cal.daysInMonth(year, m)
		if err != nil {
			return nil, err
		}
		start, err := s.cal.ToAD(Date{Year: year, Month: m, Day: 1})
		if err != nil {
			return nil, err
		}
		end, err := s.cal.ToAD(Date{Year: year, Month: m, Day: n})
		if err != nil {
			return nil, err
		}
		out.Months = append(out.Months, YearMonthSummary{
			Month: m, NameEN: monthNamesEN[m], NameNP: monthNamesNP[m],
			DaysInMonth: n,
			StartAD:     start.Format("2006-01-02"),
			EndAD:       end.Format("2006-01-02"),
		})
	}
	return out, nil
}

func yearSourceLocked(s *Service) string {
	// Live conversion is civil tables today; forecast overlay not wired.
	if s.cal != nil && s.cal.Scheme == SchemeForecast {
		return "forecast"
	}
	return "civil"
}

// HasYear reports whether the conversion calendar includes BS year.
func (s *Service) HasYear(year int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return false
	}
	_, ok := s.cal.Years[strconv.Itoa(year)]
	return ok
}
