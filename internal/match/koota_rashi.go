package match

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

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

func bhakootScore(b, g Person) KootaScore {
	dist := ((g.Rashi - b.Rashi + 12) % 12) + 1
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
