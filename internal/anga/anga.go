// Package anga computes the five angas of panchang from sidereal longitudes.
package anga

import (
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	tithiWidth     = 12.0          // degrees
	nakshatraWidth = 360.0 / 27.0  // 13°20'
	yogaWidth      = 360.0 / 27.0
	karanaWidth    = 6.0
)

var tithiNames = [...]string{
	"Pratipada", "Dwitiya", "Tritiya", "Chaturthi", "Panchami",
	"Shashthi", "Saptami", "Ashtami", "Navami", "Dashami",
	"Ekadashi", "Dwadashi", "Trayodashi", "Chaturdashi", "Purnima",
	"Pratipada", "Dwitiya", "Tritiya", "Chaturthi", "Panchami",
	"Shashthi", "Saptami", "Ashtami", "Navami", "Dashami",
	"Ekadashi", "Dwadashi", "Trayodashi", "Chaturdashi", "Amavasya",
}

var nakshatraNames = [...]string{
	"Ashwini", "Bharani", "Krittika", "Rohini", "Mrigashira", "Ardra",
	"Punarvasu", "Pushya", "Ashlesha", "Magha", "Purva Phalguni", "Uttara Phalguni",
	"Hasta", "Chitra", "Swati", "Vishakha", "Anuradha", "Jyeshtha",
	"Mula", "Purva Ashadha", "Uttara Ashadha", "Shravana", "Dhanishta", "Shatabhisha",
	"Purva Bhadrapada", "Uttara Bhadrapada", "Revati",
}

var nakshatraLords = [...]string{
	"Ketu", "Venus", "Sun", "Moon", "Mars", "Rahu",
	"Jupiter", "Saturn", "Mercury", "Ketu", "Venus", "Sun",
	"Moon", "Mars", "Rahu", "Jupiter", "Saturn", "Mercury",
	"Ketu", "Venus", "Sun", "Moon", "Mars", "Rahu",
	"Jupiter", "Saturn", "Mercury",
}

var yogaNames = [...]string{
	"Vishkambha", "Priti", "Ayushman", "Saubhagya", "Shobhana", "Atiganda",
	"Sukarma", "Dhriti", "Shula", "Ganda", "Vriddhi", "Dhruva",
	"Vyaghata", "Harshana", "Vajra", "Siddhi", "Vyatipata", "Variyan",
	"Parigha", "Shiva", "Siddha", "Sadhya", "Shubha", "Shukla",
	"Brahma", "Indra", "Vaidhriti",
}

// Yoga quality: 1 auspicious, 0 neutral, -1 inauspicious (simplified classical set).
var yogaQuality = [...]int{
	-1, 1, 1, 1, 1, -1,
	1, 1, -1, -1, 1, 1,
	-1, 1, -1, 1, -1, 1,
	-1, 1, 1, 1, 1, 1,
	1, 1, -1,
}

// Tithi is a lunar day snapshot.
type Tithi struct {
	Number         int        `json:"number"`
	Name           string     `json:"name"`
	Paksha         string     `json:"paksha"`
	Elongation     float64    `json:"elongation_deg"`
	ElapsedPercent float64    `json:"elapsed_percent"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
}

// Nakshatra is a lunar mansion snapshot.
type Nakshatra struct {
	Number int        `json:"number"`
	Name   string     `json:"name"`
	Pada   int        `json:"pada"`
	Lord   string     `json:"lord"`
	EndsAt *time.Time `json:"ends_at,omitempty"`
}

// Yoga is a luni-solar yoga snapshot.
type Yoga struct {
	Number  int        `json:"number"`
	Name    string     `json:"name"`
	Quality string     `json:"quality"`
	EndsAt  *time.Time `json:"ends_at,omitempty"`
}

// Karana is a half-tithi snapshot.
type Karana struct {
	Number  int    `json:"number"`
	Name    string `json:"name"`
	Quality string `json:"quality"`
}

// Vara is weekday by sunrise.
type Vara struct {
	Sanskrit string `json:"sanskrit_name"`
	English  string `json:"english_name"`
	Lord     string `json:"lord_planet"`
	Index    int    `json:"index"`
}

// FromLongitudes computes angas at a sample instant from sidereal Sun/Moon longitudes.
func FromLongitudes(sunLon, moonLon float64) (Tithi, Nakshatra, Yoga, Karana) {
	sunLon = ephemeris.Norm360(sunLon)
	moonLon = ephemeris.Norm360(moonLon)

	elong := ephemeris.Norm360(moonLon - sunLon)
	tithiIdx := int(math.Floor(elong / tithiWidth)) // 0–29
	if tithiIdx >= 30 {
		tithiIdx = 29
	}
	paksha := "Shukla"
	if tithiIdx >= 15 {
		paksha = "Krishna"
	}
	tithiEndFrac := math.Mod(elong, tithiWidth) / tithiWidth
	t := Tithi{
		Number:         tithiIdx + 1,
		Name:           tithiNames[tithiIdx],
		Paksha:         paksha,
		Elongation:     elong,
		ElapsedPercent: 100 * tithiEndFrac,
	}

	nIdx := int(math.Floor(moonLon / nakshatraWidth))
	if nIdx >= 27 {
		nIdx = 26
	}
	within := math.Mod(moonLon, nakshatraWidth)
	pada := int(math.Floor(within/(nakshatraWidth/4))) + 1
	if pada > 4 {
		pada = 4
	}
	n := Nakshatra{
		Number: nIdx + 1,
		Name:   nakshatraNames[nIdx],
		Pada:   pada,
		Lord:   nakshatraLords[nIdx],
	}

	sum := ephemeris.Norm360(sunLon + moonLon)
	yIdx := int(math.Floor(sum / yogaWidth))
	if yIdx >= 27 {
		yIdx = 26
	}
	q := "neutral"
	switch yogaQuality[yIdx] {
	case 1:
		q = "auspicious"
	case -1:
		q = "inauspicious"
	}
	y := Yoga{Number: yIdx + 1, Name: yogaNames[yIdx], Quality: q}

	k := karanaFromElongation(elong)
	return t, n, y, k
}

func karanaFromElongation(elong float64) Karana {
	// 60 karanas in a lunar month; each 6°.
	idx := int(math.Floor(elong / karanaWidth)) // 0–59
	if idx < 0 {
		idx = 0
	}
	if idx > 59 {
		idx = 59
	}
	var name string
	var number int
	switch {
	case idx == 0:
		name, number = "Kimstughna", 11
	case idx >= 57:
		// last three of Krishna amavasya half: Shakuni, Chatushpada, Naga
		specials := []string{"Shakuni", "Chatushpada", "Naga"}
		name = specials[idx-57]
		number = 8 + (idx - 57)
	default:
		// movable karanas cycle Bava..Vishti
		movable := []string{"Bava", "Balava", "Kaulava", "Taitila", "Gara", "Vanija", "Vishti"}
		name = movable[(idx-1)%7]
		number = ((idx - 1) % 7) + 1
	}
	quality := "auspicious"
	if name == "Vishti" || name == "Shakuni" || name == "Naga" || name == "Kimstughna" {
		quality = "inauspicious"
	}
	if name == "Taitila" || name == "Gara" {
		quality = "neutral"
	}
	return Karana{Number: number, Name: name, Quality: quality}
}

// VaraFromSunrise returns weekday ruled by the sunrise instant (in loc's zone).
func VaraFromSunrise(sunrise time.Time, tz string) (Vara, error) {
	loc, err := domain.LoadLocation(tz)
	if err != nil {
		return Vara{}, err
	}
	local := sunrise.In(loc)
	wd := local.Weekday()
	return varaFromWeekday(wd), nil
}

func varaFromWeekday(wd time.Weekday) Vara {
	names := [...]Vara{
		{Sanskrit: "Ravivar", English: "Sunday", Lord: "Sun", Index: 0},
		{Sanskrit: "Somavar", English: "Monday", Lord: "Moon", Index: 1},
		{Sanskrit: "Mangalvar", English: "Tuesday", Lord: "Mars", Index: 2},
		{Sanskrit: "Budhavar", English: "Wednesday", Lord: "Mercury", Index: 3},
		{Sanskrit: "Guruvar", English: "Thursday", Lord: "Jupiter", Index: 4},
		{Sanskrit: "Shukravar", English: "Friday", Lord: "Venus", Index: 5},
		{Sanskrit: "Shanivar", English: "Saturday", Lord: "Saturn", Index: 6},
	}
	return names[wd]
}

// FindAngaEndJD binary-searches when an anga function crosses the next boundary.
// angaValue returns current anga index 0-based; widthDeg is degrees per anga.
// lonAt returns the relevant longitude (or sum/elong) at jd.
func FindAngaEndJD(
	start domain.JulianDay,
	maxDays float64,
	currentIdx int,
	count int,
	lonAt func(jd domain.JulianDay) float64,
	widthDeg float64,
) (domain.JulianDay, error) {
	target := float64(currentIdx+1) * widthDeg
	if currentIdx+1 >= count {
		target = 360
	}
	lo := start
	hi := start + domain.JulianDay(maxDays)
	// We want the first jd where lon crosses target going forward from start.
	startLon := ephemeris.Norm360(lonAt(start))
	dist0 := forwardTo(startLon, target)
	if dist0 < 1e-9 {
		target = ephemeris.Norm360(target + widthDeg)
		if target == 0 {
			target = 360
		}
	}
	const iters = 50
	for i := 0; i < iters; i++ {
		mid := (lo + hi) / 2
		lon := ephemeris.Norm360(lonAt(mid))
		traveled := forwardDist(startLon, lon)
		need := forwardTo(startLon, target)
		if traveled >= need {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi, nil
}

func forwardTo(from, to float64) float64 {
	return ephemeris.Norm360(to - from)
}

func forwardDist(from, to float64) float64 {
	return ephemeris.Norm360(to - from)
}

// SignFromLongitude returns 1–12 and English sign name.
func SignFromLongitude(lon float64) (int, string) {
	lon = ephemeris.Norm360(lon)
	idx := int(math.Floor(lon / 30))
	if idx >= 12 {
		idx = 11
	}
	names := [...]string{
		"Aries", "Taurus", "Gemini", "Cancer", "Leo", "Virgo",
		"Libra", "Scorpio", "Sagittarius", "Capricorn", "Aquarius", "Pisces",
	}
	return idx + 1, names[idx]
}

// DMS splits longitude within a sign into degrees, minutes, seconds.
func DMS(lon float64) (deg, min, sec int) {
	lon = ephemeris.Norm360(lon)
	inSign := math.Mod(lon, 30)
	deg = int(math.Floor(inSign))
	frac := (inSign - float64(deg)) * 60
	min = int(math.Floor(frac))
	sec = int(math.Floor((frac - float64(min)) * 60))
	return deg, min, sec
}

// BodyName returns a display name.
func BodyName(b ephemeris.Body) string {
	switch b {
	case ephemeris.Sun:
		return "Sun"
	case ephemeris.Moon:
		return "Moon"
	case ephemeris.Mercury:
		return "Mercury"
	case ephemeris.Venus:
		return "Venus"
	case ephemeris.Mars:
		return "Mars"
	case ephemeris.Jupiter:
		return "Jupiter"
	case ephemeris.Saturn:
		return "Saturn"
	case ephemeris.Rahu:
		return "Rahu"
	case ephemeris.Ketu:
		return "Ketu"
	default:
		return fmt.Sprintf("Body(%d)", b)
	}
}
