// Package vaishnava: Madhva/Drik Vaishnava Ekadashi (Arunodaya = sunrise − 96m).
package vaishnava

import "time"

// ArunodayaLead is four ghatikas before sunrise.
const ArunodayaLead = 96 * time.Minute

func ArunodayaInstant(sunrise time.Time) time.Time {
	return sunrise.Add(-ArunodayaLead)
}
