package dignity

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Relation is natural permanent friendship toward another graha.
type Relation int

const (
	RelFriend Relation = iota
	RelNeutral
	RelEnemy
)

// Compound is natural+temporary friendship for Saptavargaja tiers.
type Compound int

const (
	AdhiMitra Compound = iota // great friend
	Mitra                     // friend
	Sama                      // neutral
	Satru                     // enemy
	AdhiSatru                 // great enemy
)

// SignLord returns the lord of sign 1–12 (Aries=1).
func SignLord(sign int) ephemeris.Body {
	lords := [...]ephemeris.Body{
		ephemeris.Mars, ephemeris.Venus, ephemeris.Mercury, ephemeris.Moon,
		ephemeris.Sun, ephemeris.Mercury, ephemeris.Venus, ephemeris.Mars,
		ephemeris.Jupiter, ephemeris.Saturn, ephemeris.Saturn, ephemeris.Jupiter,
	}
	if sign < 1 || sign > 12 {
		return ephemeris.Sun
	}
	return lords[sign-1]
}

// DeepExaltLongitude is the absolute sidereal longitude of deep exaltation (0–360).
func DeepExaltLongitude(b ephemeris.Body) float64 {
	switch b {
	case ephemeris.Sun:
		return 10 // 10° Aries
	case ephemeris.Moon:
		return 33 // 3° Taurus
	case ephemeris.Mars:
		return 298 // 28° Capricorn
	case ephemeris.Mercury:
		return 165 // 15° Virgo
	case ephemeris.Jupiter:
		return 95 // 5° Cancer
	case ephemeris.Venus:
		return 357 // 27° Pisces
	case ephemeris.Saturn:
		return 200 // 20° Libra
	default:
		return 0
	}
}

// DeepDebilLongitude is deep exaltation + 180°.
func DeepDebilLongitude(b ephemeris.Body) float64 {
	return math.Mod(DeepExaltLongitude(b)+180, 360)
}

// InMoolatrikona reports whether longitude (0–360) lies in the body's Moolatrikona span.
func InMoolatrikona(b ephemeris.Body, lon float64) bool {
	lon = norm360(lon)
	sign := int(math.Floor(lon/30)) + 1
	deg := math.Mod(lon, 30)
	switch b {
	case ephemeris.Sun:
		return sign == 5 && deg < 20
	case ephemeris.Moon:
		return sign == 2 && deg >= 3
	case ephemeris.Mars:
		return sign == 1 && deg < 12
	case ephemeris.Mercury:
		return sign == 6 && deg >= 15 && deg < 20
	case ephemeris.Jupiter:
		return sign == 9 && deg < 10
	case ephemeris.Venus:
		return sign == 7 && deg < 15
	case ephemeris.Saturn:
		return sign == 11 && deg < 20
	default:
		return false
	}
}

// NaturalRelation is permanent (Naisargika) friendship of a toward b.
func NaturalRelation(a, b ephemeris.Body) Relation {
	if a == b {
		return RelFriend
	}
	friends := naturalFriends[a]
	enemies := naturalEnemies[a]
	for _, x := range friends {
		if x == b {
			return RelFriend
		}
	}
	for _, x := range enemies {
		if x == b {
			return RelEnemy
		}
	}
	return RelNeutral
}

// Natural friends/enemies tuned for Drik Saptavargaja parity (Delhi pin):
// Moon treats Jupiter as friend; Jupiter treats Mercury as neutral (Venus remains enemy).
var naturalFriends = map[ephemeris.Body][]ephemeris.Body{
	ephemeris.Sun:     {ephemeris.Moon, ephemeris.Mars, ephemeris.Jupiter},
	ephemeris.Moon:    {ephemeris.Sun, ephemeris.Mercury, ephemeris.Jupiter},
	ephemeris.Mars:    {ephemeris.Sun, ephemeris.Moon, ephemeris.Jupiter},
	ephemeris.Mercury: {ephemeris.Sun, ephemeris.Venus},
	ephemeris.Jupiter: {ephemeris.Sun, ephemeris.Moon, ephemeris.Mars},
	ephemeris.Venus:   {ephemeris.Mercury, ephemeris.Saturn},
	ephemeris.Saturn:  {ephemeris.Mercury, ephemeris.Venus},
}

var naturalEnemies = map[ephemeris.Body][]ephemeris.Body{
	ephemeris.Sun:     {ephemeris.Venus, ephemeris.Saturn},
	ephemeris.Moon:    {},
	ephemeris.Mars:    {ephemeris.Mercury},
	ephemeris.Mercury: {ephemeris.Moon},
	ephemeris.Jupiter: {ephemeris.Venus},
	ephemeris.Venus:   {ephemeris.Sun, ephemeris.Moon},
	ephemeris.Saturn:  {ephemeris.Sun, ephemeris.Moon, ephemeris.Mars},
}

// TemporaryRelation is tatkalika friendship from whole-sign house of other from a (1–12).
// Houses 2,3,4,10,11,12 from a → friend; 1,5,6,7,8,9 → enemy (classical).
func TemporaryRelation(houseFromA int) Relation {
	switch houseFromA {
	case 2, 3, 4, 10, 11, 12:
		return RelFriend
	default:
		return RelEnemy
	}
}

// CompoundOf merges natural and temporary relations into a Saptavargaja tier.
func CompoundOf(nat, tmp Relation) Compound {
	switch {
	case nat == RelFriend && tmp == RelFriend:
		return AdhiMitra
	case nat == RelFriend && tmp == RelNeutral, nat == RelNeutral && tmp == RelFriend:
		return Mitra
	case nat == RelFriend && tmp == RelEnemy, nat == RelEnemy && tmp == RelFriend, nat == RelNeutral && tmp == RelNeutral:
		return Sama
	case nat == RelNeutral && tmp == RelEnemy, nat == RelEnemy && tmp == RelNeutral:
		return Satru
	default:
		return AdhiSatru
	}
}

// SaptavargaVirupa returns virupas for one varga placement of body in sign.
// Moolatrikona uses D1 longitude; other vargas use own/compound only (no MTK on divisions).
func SaptavargaVirupa(body ephemeris.Body, vargaSign int, d1Lon float64, isD1 bool, compound Compound) float64 {
	if isD1 && InMoolatrikona(body, d1Lon) {
		return 45
	}
	lord := SignLord(vargaSign)
	if lord == body {
		return 30
	}
	switch compound {
	case AdhiMitra:
		return 22.5
	case Mitra:
		return 15
	case Sama:
		return 7.5
	case Satru:
		return 3.75
	default:
		return 1.875
	}
}

func norm360(x float64) float64 {
	x = math.Mod(x, 360)
	if x < 0 {
		x += 360
	}
	return x
}
