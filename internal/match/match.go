package match

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// CancellationSchool documents which exception table is applied.
const CancellationSchool = "north_indian_common"

// Person is one partner identified by Moon longitude (sidereal).
type Person struct {
	Label         string  `json:"label,omitempty"`
	MoonLongitude float64 `json:"moon_longitude"`
	Nakshatra     int     `json:"nakshatra"` // 1–27
	Pada          int     `json:"pada"`      // 1–4
	Rashi         int     `json:"rashi"`     // 1–12
	RashiName     string  `json:"rashi_name"`
	NakshatraName string  `json:"nakshatra_name"`
}

// KootaScore is one of the eight kootas.
type KootaScore struct {
	Name     string  `json:"name"`
	Max      float64 `json:"max"`
	Obtained float64 `json:"obtained"`
	Detail   string  `json:"detail,omitempty"`
}

// Result is Ashta Koota compatibility.
type Result struct {
	Boy                 Person       `json:"boy"`
	Girl                Person       `json:"girl"`
	Kootas              []KootaScore `json:"kootas"`
	Total               float64      `json:"total"`
	Maximum             float64      `json:"maximum"`
	Verdict             string       `json:"verdict"`
	NadiDosha           bool         `json:"nadi_dosha"`
	BhakootDosha        bool         `json:"bhakoot_dosha"`
	NadiCancelled       bool         `json:"nadi_cancelled"`
	BhakootCancelled    bool         `json:"bhakoot_cancelled"`
	NadiCancelReason    string       `json:"nadi_cancel_reason,omitempty"`
	BhakootCancelReason string       `json:"bhakoot_cancel_reason,omitempty"`
	CancellationSchool  string       `json:"cancellation_school,omitempty"`
}

// FromMoonLongitudes scores boy vs girl using classical Ashta Koota tables.
func FromMoonLongitudes(boyMoon, girlMoon float64) (*Result, error) {
	boy, err := personFromMoon("boy", boyMoon)
	if err != nil {
		return nil, err
	}
	girl, err := personFromMoon("girl", girlMoon)
	if err != nil {
		return nil, err
	}
	return Score(boy, girl), nil
}

func personFromMoon(label string, lon float64) (Person, error) {
	lon = ephemeris.Norm360(lon)
	_, nakObj, _, _ := anga.FromLongitudes(0, lon)
	sn, name := anga.SignFromLongitude(lon)
	if nakObj.Number < 1 || nakObj.Number > 27 {
		return Person{}, fmt.Errorf("match: invalid nakshatra for lon=%v", lon)
	}
	return Person{
		Label: label, MoonLongitude: lon,
		Nakshatra: nakObj.Number, Pada: nakObj.Pada,
		Rashi: sn, RashiName: name, NakshatraName: nakObj.Name,
	}, nil
}

// Score computes kootas from two resolved persons, then applies Nadi/Bhakoot cancellations.
func Score(boy, girl Person) *Result {
	ks := []KootaScore{
		varnaScore(boy, girl),
		vashyaScore(boy, girl),
		taraScore(boy, girl),
		yoniScore(boy, girl),
		grahaMaitriScore(boy, girl),
		ganaScore(boy, girl),
		bhakootScore(boy, girl),
		nadiScore(boy, girl),
	}
	res := &Result{
		Boy: boy, Girl: girl, Kootas: ks,
		Maximum: 36, CancellationSchool: CancellationSchool,
	}
	applyCancellations(res)
	var total float64
	for _, k := range res.Kootas {
		total += k.Obtained
	}
	res.Total = total
	res.Verdict = verdict(total)
	return res
}

// applyCancellations restores Nadi/Bhakoot under north_indian_common exceptions.
func applyCancellations(res *Result) {
	boy, girl := res.Boy, res.Girl
	maitri := friendScore(rashiLord[boy.Rashi-1], rashiLord[girl.Rashi-1])

	nadiIdx, bhakootIdx := 7, 6
	if res.Kootas[nadiIdx].Obtained == 0 {
		res.NadiDosha = true
		switch {
		case boy.Rashi == girl.Rashi:
			cancelNadi(res, nadiIdx, "same Moon rashi")
		case boy.Nakshatra == girl.Nakshatra && boy.Pada != girl.Pada:
			cancelNadi(res, nadiIdx, "same nakshatra, different pada")
		case maitri >= 5:
			cancelNadi(res, nadiIdx, "Moon rashi lords are mutual friends")
		}
	}
	if res.Kootas[bhakootIdx].Obtained == 0 {
		res.BhakootDosha = true
		if maitri >= 5 {
			cancelBhakoot(res, bhakootIdx, "Moon rashi lords are mutual friends")
		}
	}
}

func cancelNadi(res *Result, idx int, reason string) {
	res.Kootas[idx].Obtained = res.Kootas[idx].Max
	res.Kootas[idx].Detail = joinDetail(res.Kootas[idx].Detail, "cancelled: "+reason)
	res.NadiDosha = false
	res.NadiCancelled = true
	res.NadiCancelReason = reason
}

func cancelBhakoot(res *Result, idx int, reason string) {
	res.Kootas[idx].Obtained = res.Kootas[idx].Max
	res.Kootas[idx].Detail = joinDetail(res.Kootas[idx].Detail, "cancelled: "+reason)
	res.BhakootDosha = false
	res.BhakootCancelled = true
	res.BhakootCancelReason = reason
}

func joinDetail(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

func verdict(total float64) string {
	switch {
	case total >= 32:
		return "excellent"
	case total >= 24:
		return "good"
	case total >= 18:
		return "acceptable"
	default:
		return "poor"
	}
}
