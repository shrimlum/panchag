package vaishnava

// MahadwadashiType is a Drik-style label for why a Vaishnava fast may sit on Dwadashi.
// Classification does not change ObservesEkadashi.
type MahadwadashiType string

const (
	MahadwadashiNone           MahadwadashiType = ""
	MahadwadashiPakshavardhini MahadwadashiType = "pakshavardhini"
	MahadwadashiTrisparsha     MahadwadashiType = "trisparsha"
	MahadwadashiVanjuli        MahadwadashiType = "vanjuli"
	MahadwadashiUnmilini       MahadwadashiType = "unmilini"
	MahadwadashiJayanti        MahadwadashiType = "jayanti"
)

const (
	rohiniNakshatra    = 4
	punarvasuNakshatra = 7
)

// MahadwadashiInput is sunrise-window samples around Ekadashi/Dwadashi.
type MahadwadashiInput struct {
	Target                   int
	Sunrise, Madhyahna       int
	NextSunrise              int
	Arunodaya, NextArunodaya int
	UpcomingSunriseTithis    []int
	SunriseNakshatra         int
	NextSunriseNakshatra     int
}

// ClassifyMahadwadashi labels Pakshavardhini, Trisparsha, Vanjuli, Unmilini, or Jayanti.
// First matching type wins; ObservesEkadashi is not consulted.
func ClassifyMahadwadashi(in MahadwadashiInput) MahadwadashiType {
	if in.Target != ShuklaEkadashi && in.Target != KrishnaEkadashi {
		return MahadwadashiNone
	}
	dashami := in.Target - 1
	dwadashi := in.Target + 1
	shukla := in.Target == ShuklaEkadashi
	if len(in.UpcomingSunriseTithis) > 0 && PakshaVardhini(shukla, in.UpcomingSunriseTithis) {
		return MahadwadashiPakshavardhini
	}
	if in.Sunrise == dashami && in.NextSunrise == dwadashi {
		return MahadwadashiTrisparsha
	}
	if in.Sunrise == in.Target && in.NextSunrise == dwadashi && in.NextArunodaya == in.Target {
		return MahadwadashiVanjuli
	}
	if in.Sunrise == dashami && in.Madhyahna == in.Target && in.NextSunrise == in.Target {
		return MahadwadashiUnmilini
	}
	if in.Sunrise == dwadashi && jayantiNakshatra(in.SunriseNakshatra) {
		return MahadwadashiJayanti
	}
	if in.NextSunrise == dwadashi && jayantiNakshatra(in.NextSunriseNakshatra) {
		return MahadwadashiJayanti
	}
	return MahadwadashiNone
}

func jayantiNakshatra(n int) bool {
	return n == rohiniNakshatra || n == punarvasuNakshatra
}
