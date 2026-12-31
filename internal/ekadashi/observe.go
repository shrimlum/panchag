// Package ekadashi: Smarta Udaya / kshaya / alpa-Gauna observance for tithi 11/26.
package ekadashi

import "time"

const (
	ShuklaEkadashi  = 11
	KrishnaEkadashi = 26
	// AlpaShortWindow is 1 muhurta after sunrise (very short leftover).
	AlpaShortWindow = 48 * time.Minute
	// AlpaWindow is 2 muhurtas after sunrise (medium leftover + late start).
	AlpaWindow = 96 * time.Minute
)

// ObserveIn is sunrise-window tithi samples for ObservesSmarta.
// Alpa / Short are tithi numbers at sunrise+AlpaWindow / +AlpaShortWindow (0 = unknown).
type ObserveIn struct {
	Sunrise, NextSunrise, PrevSunrise int
	Alpa, NextAlpa, PrevAlpa          int
	Short, NextShort                  int
}

// ObservesSmarta reports the Smarta fast day for tithi 11/26.
//
// Hierarchy (Drik 2016–2028 KTM+CHI):
//  1. Kshaya / Trisparsha — Dashami at this sunrise and Dwadashi at the next → today.
//  2. Alpa-Gauna — Dashami at sunrise, next sunrise still Ekadashi, and either
//     leftover dies within 1 muhurta, or leftover dies within 2 muhurtas and
//     Ekadashi had not started by this sunrise+2 muhurtas (late start). Skip the
//     short next Udaya. Unmilini (early start, leftover still Ekadashi at +1
//     muhurta) stays on first Udaya.
//  3. First Udaya — first sunrise that holds Ekadashi (Vanjuli, Pakshavardhini).
func ObservesSmarta(target int, in ObserveIn) bool {
	if !validTarget(target) {
		return false
	}
	if isKshaya(target, in.Sunrise, in.NextSunrise) {
		return true
	}
	if isAlpaGauna(target, in.Sunrise, in.NextSunrise, in.Alpa, in.NextAlpa, in.NextShort) {
		return true
	}
	if isAlpaGauna(target, in.PrevSunrise, in.Sunrise, in.PrevAlpa, in.Alpa, in.Short) {
		return false
	}
	return in.Sunrise == target && in.PrevSunrise != target
}

func isKshaya(target, sunrise, nextSunrise int) bool {
	if nextSunrise < 1 {
		return false
	}
	dwa := target + 1
	if dwa > 30 {
		dwa = 1
	}
	return sunrise == target-1 && nextSunrise == dwa
}

func isAlpaGauna(target, sunrise, nextSunrise, todayAlpa, nextAlpa, nextShort int) bool {
	if sunrise != target-1 || nextSunrise != target {
		return false
	}
	if nextShort > 0 && nextShort != target {
		return true
	}
	return nextAlpa > 0 && nextAlpa != target && todayAlpa > 0 && todayAlpa != target
}

func validTarget(target int) bool {
	return target == ShuklaEkadashi || target == KrishnaEkadashi
}
