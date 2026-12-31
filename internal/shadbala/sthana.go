package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/varga"
)

// UcchaVirupa is exaltation strength from deep debilitation arc / 3 (0–60).
func UcchaVirupa(b ephemeris.Body, lon float64) float64 {
	debil := dignity.DeepDebilLongitude(b)
	arc := norm360(lon - debil)
	if arc > 180 {
		arc = 360 - arc
	}
	return ClampVirupa(arc / 3)
}

// KendradiVirupa: Kendra 60, Panaphara 30, Apoklima 15.
func KendradiVirupa(house int) float64 {
	switch house {
	case 1, 4, 7, 10:
		return 60
	case 2, 5, 8, 11:
		return 30
	default:
		return 15
	}
}

// OjhayugmaVirupa: Moon/Venus even Rasi+Navamsa; others odd — 15 each.
func OjhayugmaVirupa(b ephemeris.Body, rasiSign, navamsaSign int) float64 {
	wantEven := b == ephemeris.Moon || b == ephemeris.Venus
	pts := 0.0
	rasiEven := rasiSign%2 == 0
	navEven := navamsaSign%2 == 0
	if wantEven {
		if rasiEven {
			pts += 15
		}
		if navEven {
			pts += 15
		}
	} else {
		if !rasiEven {
			pts += 15
		}
		if !navEven {
			pts += 15
		}
	}
	return pts
}

// DrekkanaVirupa: 1st=male, 2nd=female, 3rd=neuter.
// Female grahas flip on even signs (want 1st); males/neuters never flip (Drik Sun vs Venus).
// Dual signs also award female grahas in the 3rd drekkana (Drik Moon).
func DrekkanaVirupa(b ephemeris.Body, lon float64) float64 {
	lon = norm360(lon)
	sign := int(lon/30) + 1
	part := int(math.Mod(lon, 30) / 10) // 0,1,2
	even := sign%2 == 0
	dual := sign == 3 || sign == 6 || sign == 9 || sign == 12
	var want int
	switch b {
	case ephemeris.Sun, ephemeris.Mars, ephemeris.Jupiter:
		want = 0
	case ephemeris.Moon, ephemeris.Venus:
		want = 1
		if even {
			want = 0
		}
		if dual && part == 2 {
			return 15
		}
	case ephemeris.Mercury, ephemeris.Saturn:
		want = 2
	default:
		return 0
	}
	if part == want {
		return 15
	}
	return 0
}

// SaptavargajaVirupa sums D1,D2,D3,D7,D9,D12,D30 placements.
// posBy maps body name → D1 longitude; vargas maps chart id → placements; lordsBy maps body→house for tatkalika.
func SaptavargajaVirupa(
	b ephemeris.Body,
	name string,
	d1Lon float64,
	d1Sign int,
	vargas map[string][]varga.Placement,
	houseByBody map[string]int,
) float64 {
	charts := []string{"D1", "D2", "D3", "D7", "D9", "D12", "D30"}
	sum := 0.0
	for _, cid := range charts {
		sign := d1Sign
		if cid != "D1" {
			pls := vargas[cid]
			found := false
			for _, p := range pls {
				if p.Body == name {
					sign = p.SignNumber
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		lord := dignity.SignLord(sign)
		lordName := bodyName(lord)
		// Tatkalika from graha's D1 house to lord's D1 house.
		hMe := houseByBody[name]
		hLord := houseByBody[lordName]
		tmp := dignity.TemporaryRelation(houseFromHouse(hMe, hLord))
		if lord == b {
			tmp = dignity.RelFriend // own
		}
		nat := dignity.NaturalRelation(b, lord)
		if lord == b {
			nat = dignity.RelFriend
		}
		comp := dignity.CompoundOf(nat, tmp)
		sum += dignity.SaptavargaVirupa(b, sign, d1Lon, cid == "D1", comp)
	}
	return sum
}

func houseFromHouse(fromHouse, otherHouse int) int {
	return ((otherHouse-fromHouse+12)%12) + 1
}

func bodyName(b ephemeris.Body) string {
	switch b {
	case ephemeris.Sun:
		return "Sun"
	case ephemeris.Moon:
		return "Moon"
	case ephemeris.Mars:
		return "Mars"
	case ephemeris.Mercury:
		return "Mercury"
	case ephemeris.Jupiter:
		return "Jupiter"
	case ephemeris.Venus:
		return "Venus"
	case ephemeris.Saturn:
		return "Saturn"
	default:
		return ""
	}
}

// ComputeSthana assembles SthanaParts.
func ComputeSthana(
	b ephemeris.Body,
	name string,
	lon float64,
	sign, house int,
	navamsaSign int,
	vargas map[string][]varga.Placement,
	houseByBody map[string]int,
) SthanaParts {
	p := SthanaParts{
		Uccha:        UcchaVirupa(b, lon),
		Saptavargaja: SaptavargajaVirupa(b, name, lon, sign, vargas, houseByBody),
		Ojhayugma:    OjhayugmaVirupa(b, sign, navamsaSign),
		Kendradi:     KendradiVirupa(house),
		Drekkana:     DrekkanaVirupa(b, lon),
	}
	p.Total = p.Uccha + p.Saptavargaja + p.Ojhayugma + p.Kendradi + p.Drekkana
	return p
}
