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

// applyCancellations uses north_indian_common exceptions:
// Nadi: same Moon rashi; OR same nakshatra different pada; OR mutual rashi-lord friendship (GrahaMaitri=5).
// Bhakoot: mutual rashi-lord friendship (GrahaMaitri=5).
// When cancelled, full koota points are restored and the dosha flag is cleared.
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

// Moon-sign varna: Aries/Leo/Sag=Kshatriya(2), Taurus/Virgo/Cap=Vaishya(1),
// Gemini/Libra/Aqu=Shudra(0), Cancer/Sco/Pis=Brahmin(3).
var rashiVarna = [12]int{2, 1, 0, 3, 2, 1, 0, 3, 2, 1, 0, 3}

func varnaScore(b, g Person) KootaScore {
	bv, gv := rashiVarna[b.Rashi-1], rashiVarna[g.Rashi-1]
	pts := 0.0
	if bv >= gv {
		pts = 1
	}
	return KootaScore{Name: "Varna", Max: 1, Obtained: pts}
}

type vashyaKind int

const (
	vHuman vashyaKind = iota
	vQuad
	vWater
	vInsect
	vWild
)

var rashiVashya = [12]vashyaKind{
	vQuad, vQuad, vHuman, vWater, vWild, vHuman,
	vHuman, vInsect, vHuman, vWater, vHuman, vWater,
}

func vashyaScore(b, g Person) KootaScore {
	bk, gk := rashiVashya[b.Rashi-1], rashiVashya[g.Rashi-1]
	pts := 0.0
	switch {
	case bk == gk:
		pts = 2
	case boyControls(bk, gk):
		pts = 1
	case (bk == vWild && (gk == vQuad || gk == vHuman)) || (gk == vWild && (bk == vQuad || bk == vHuman)):
		pts = 0.5
	}
	return KootaScore{Name: "Vashya", Max: 2, Obtained: pts}
}

func boyControls(boy, girl vashyaKind) bool {
	switch boy {
	case vQuad:
		return girl == vHuman || girl == vWater
	case vHuman:
		return girl == vQuad || girl == vWater || girl == vInsect
	case vWater:
		return girl == vHuman
	case vWild:
		return girl == vQuad
	case vInsect:
		return girl == vHuman
	}
	return false
}

func taraScore(b, g Person) KootaScore {
	diff := ((b.Nakshatra-g.Nakshatra+27)%27) + 1
	mod := diff % 9
	if mod == 0 {
		mod = 9
	}
	pts := 0.0
	switch mod {
	case 1, 2, 4, 6, 8, 9:
		pts = 3
	}
	return KootaScore{Name: "Tara", Max: 3, Obtained: pts, Detail: fmt.Sprintf("count=%d tara=%d", diff, mod)}
}

var nakYoni = [27]int{
	0, 1, 2, 3, 3, 5, 6, 7, 6, 9, 9, 11,
	12, 13, 12, 13, 16, 16, 5, 19, 20, 19, 22, 0,
	22, 11, 1,
}

var yoniEnemy = map[[2]int]bool{
	{0, 5}: true, {5, 0}: true,
	{3, 20}: true, {20, 3}: true,
	{6, 19}: true, {19, 6}: true,
	{7, 12}: true, {12, 7}: true,
	{9, 16}: true, {16, 9}: true,
	{11, 13}: true, {13, 11}: true,
	{1, 22}: true, {22, 1}: true,
	{2, 16}: true, {16, 2}: true,
}

func yoniScore(b, g Person) KootaScore {
	by, gy := nakYoni[b.Nakshatra-1], nakYoni[g.Nakshatra-1]
	pts := 3.0
	if by == gy {
		pts = 4
	} else if yoniEnemy[[2]int{by, gy}] {
		pts = 0
	}
	return KootaScore{Name: "Yoni", Max: 4, Obtained: pts}
}

var rashiLord = [12]ephemeris.Body{
	ephemeris.Mars, ephemeris.Venus, ephemeris.Mercury, ephemeris.Moon,
	ephemeris.Sun, ephemeris.Mercury, ephemeris.Venus, ephemeris.Mars,
	ephemeris.Jupiter, ephemeris.Saturn, ephemeris.Saturn, ephemeris.Jupiter,
}

func friendScore(a, b ephemeris.Body) float64 {
	if a == b {
		return 5
	}
	friends := map[ephemeris.Body][]ephemeris.Body{
		ephemeris.Sun:     {ephemeris.Moon, ephemeris.Mars, ephemeris.Jupiter},
		ephemeris.Moon:    {ephemeris.Sun, ephemeris.Mercury},
		ephemeris.Mars:    {ephemeris.Sun, ephemeris.Moon, ephemeris.Jupiter},
		ephemeris.Mercury: {ephemeris.Sun, ephemeris.Venus},
		ephemeris.Jupiter: {ephemeris.Sun, ephemeris.Moon, ephemeris.Mars},
		ephemeris.Venus:   {ephemeris.Mercury, ephemeris.Saturn},
		ephemeris.Saturn:  {ephemeris.Mercury, ephemeris.Venus},
	}
	enemies := map[ephemeris.Body][]ephemeris.Body{
		ephemeris.Sun:     {ephemeris.Venus, ephemeris.Saturn},
		ephemeris.Mars:    {ephemeris.Mercury},
		ephemeris.Mercury: {ephemeris.Moon},
		ephemeris.Jupiter: {ephemeris.Mercury, ephemeris.Venus},
		ephemeris.Venus:   {ephemeris.Sun, ephemeris.Moon},
		ephemeris.Saturn:  {ephemeris.Sun, ephemeris.Moon, ephemeris.Mars},
	}
	has := func(xs []ephemeris.Body, v ephemeris.Body) bool {
		for _, x := range xs {
			if x == v {
				return true
			}
		}
		return false
	}
	ab, ba := has(friends[a], b), has(friends[b], a)
	ae, be := has(enemies[a], b), has(enemies[b], a)
	switch {
	case ab && ba:
		return 5
	case ab || ba:
		return 4
	case ae && be:
		return 0
	case ae || be:
		return 1
	default:
		return 3
	}
}

func grahaMaitriScore(b, g Person) KootaScore {
	return KootaScore{Name: "GrahaMaitri", Max: 5, Obtained: friendScore(rashiLord[b.Rashi-1], rashiLord[g.Rashi-1])}
}

var nakGana = [27]int{
	0, 1, 2, 1, 0, 1, 0, 0, 2, 2, 1, 1,
	0, 2, 0, 2, 0, 2, 2, 1, 1, 0, 2, 2,
	1, 1, 0,
}

func ganaScore(b, g Person) KootaScore {
	bg, gg := nakGana[b.Nakshatra-1], nakGana[g.Nakshatra-1]
	pts := 0.0
	switch {
	case bg == gg:
		pts = 6
	case (bg == 0 && gg == 1) || (bg == 1 && gg == 0):
		pts = 5
	case (bg == 1 && gg == 2) || (bg == 2 && gg == 1):
		pts = 1
	}
	return KootaScore{Name: "Gana", Max: 6, Obtained: pts}
}

func bhakootScore(b, g Person) KootaScore {
	dist := ((g.Rashi-b.Rashi+12)%12) + 1
	pts := 7.0
	dosha := false
	switch dist {
	case 2, 5, 6, 8, 9, 12:
		pts = 0
		dosha = true
	case 1, 3, 4, 7, 10, 11:
		pts = 7
		dosha = false
	}
	return KootaScore{Name: "Bhakoot", Max: 7, Obtained: pts, Detail: fmt.Sprintf("dist=%d dosha=%v", dist, dosha)}
}

var nakNadi = [27]int{
	0, 1, 2, 0, 1, 2, 0, 1, 2, 0, 1, 2,
	0, 1, 2, 0, 1, 2, 0, 1, 2, 0, 1, 2,
	0, 1, 2,
}

func nadiScore(b, g Person) KootaScore {
	pts := 8.0
	if nakNadi[b.Nakshatra-1] == nakNadi[g.Nakshatra-1] {
		pts = 0
	}
	return KootaScore{Name: "Nadi", Max: 8, Obtained: pts}
}
