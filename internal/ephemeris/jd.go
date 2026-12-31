package ephemeris

import (
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

const (
	jdUnixEpoch = 2440587.5
	secondsDay  = 86400.0
)

// TimeToJulianDay converts a UTC time to Julian Day.
func TimeToJulianDay(t time.Time) domain.JulianDay {
	t = t.UTC()
	unix := float64(t.Unix()) + float64(t.Nanosecond())/1e9
	return domain.JulianDay(jdUnixEpoch + unix/secondsDay)
}

// JulianDayToTime converts a Julian Day (UTC scale) to time.Time in UTC.
func JulianDayToTime(jd domain.JulianDay) time.Time {
	secs := (float64(jd) - jdUnixEpoch) * secondsDay
	sec := int64(math.Floor(secs))
	nsec := int64((secs - math.Floor(secs)) * 1e9)
	return time.Unix(sec, nsec).UTC()
}

// CivilDateStartJD returns JD of local midnight for y-m-d in the given IANA zone.
func CivilDateStartJD(year, month, day int, tz string) (domain.JulianDay, error) {
	loc, err := domain.LoadLocation(tz)
	if err != nil {
		return 0, err
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
	return TimeToJulianDay(t), nil
}

// Norm360 normalizes degrees into [0, 360).
func Norm360(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg < 0 {
		deg += 360
	}
	return deg
}

// DeltaAngle returns the signed smallest difference b-a in (-180, 180].
func DeltaAngle(a, b float64) float64 {
	d := Norm360(b - a)
	if d > 180 {
		d -= 360
	}
	return d
}

const (
	minAltitudeM = -500.0
	maxAltitudeM = 9000.0
)

// ValidateLocation checks lat/lon ranges and a finite altitude in meters.
func ValidateLocation(loc domain.Location) error {
	if math.IsNaN(loc.Latitude) || math.IsNaN(loc.Longitude) ||
		math.IsInf(loc.Latitude, 0) || math.IsInf(loc.Longitude, 0) ||
		loc.Latitude < -90 || loc.Latitude > 90 || loc.Longitude < -180 || loc.Longitude > 180 {
		return fmt.Errorf("%w: lat=%v lon=%v", domain.ErrInvalidLocation, loc.Latitude, loc.Longitude)
	}
	if math.IsNaN(loc.Altitude) || math.IsInf(loc.Altitude, 0) ||
		loc.Altitude < minAltitudeM || loc.Altitude > maxAltitudeM {
		return fmt.Errorf("%w: alt=%v", domain.ErrInvalidLocation, loc.Altitude)
	}
	return nil
}
