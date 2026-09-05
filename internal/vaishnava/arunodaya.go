// Package vaishnava implements Madhva/Drik-class Vaishnava Ekadashi observance.
//
// Arunodaya is four ghatikas (4 × 24 minutes = 96 minutes) before sunrise.
package vaishnava

import "time"

// ArunodayaLead is the classical Madhva Arunodaya interval before sunrise.
const ArunodayaLead = 96 * time.Minute

// ArunodayaInstant returns sunrise minus four ghatikas (96 minutes).
func ArunodayaInstant(sunrise time.Time) time.Time {
	return sunrise.Add(-ArunodayaLead)
}
