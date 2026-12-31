package bs

import (
	"fmt"
	"strconv"
	"time"
)

// YearADBounds returns inclusive civil AD bounds for a Bikram Sambat year:
// Baisakh 1 through the last day of Chaitra.
func (s *Service) YearADBounds(bsYear int) (start, end time.Time, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return time.Time{}, time.Time{}, fmt.Errorf("bs: nil calendar")
	}
	if _, ok := s.cal.Years[strconv.Itoa(bsYear)]; !ok {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: year %d", ErrOutOfRange, bsYear)
	}
	start, err = s.cal.ToAD(Date{Year: bsYear, Month: 1, Day: 1})
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	n, err := s.cal.daysInMonth(bsYear, 12)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err = s.cal.ToAD(Date{Year: bsYear, Month: 12, Day: n})
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}

// BSYearFromAD returns the Bikram Sambat year for a Gregorian civil date.
func (s *Service) BSYearFromAD(ad time.Time) (int, error) {
	d, err := s.FromAD(ad)
	if err != nil {
		return 0, err
	}
	return d.Year, nil
}
