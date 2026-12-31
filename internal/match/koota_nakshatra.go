package match

import "fmt"

func taraScore(b, g Person) KootaScore {
	diff := ((b.Nakshatra - g.Nakshatra + 27) % 27) + 1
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
