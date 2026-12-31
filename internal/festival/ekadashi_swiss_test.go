//go:build cgo && swiss

package festival_test

import "testing"

// KTM 2026 Drik pins: alpa-Gauna Yogini/Devutthana, Vanjuli first Udaya, Pakshavardhini Udaya.
func TestSmartaEkadashiDrik2026Swiss(t *testing.T) {
	svc, ktm, _ := drikSwissSvc(t)
	type pin struct {
		id      string
		y, m, d int
		want    bool
	}
	for _, p := range []pin{
		{"ekadashi-krishna", 2026, 7, 10, true},
		{"ekadashi-krishna", 2026, 7, 11, false},
		{"ekadashi-krishna-vaishnava", 2026, 7, 10, false},
		{"ekadashi-krishna-vaishnava", 2026, 7, 11, true},
		{"ekadashi-shukla", 2026, 11, 20, true},
		{"ekadashi-shukla", 2026, 11, 21, false},
		{"ekadashi-shukla", 2026, 8, 23, true},
		{"ekadashi-shukla", 2026, 8, 24, false},
		{"ekadashi-shukla", 2026, 6, 25, true},
		{"ekadashi-shukla-vaishnava", 2026, 6, 25, false},
		{"ekadashi-shukla-vaishnava", 2026, 6, 26, true},
	} {
		got := drikHasFestival(t, svc, ktm, p.id, p.y, p.m, p.d)
		if got != p.want {
			t.Errorf("%s %04d-%02d-%02d got %v want %v", p.id, p.y, p.m, p.d, got, p.want)
		}
	}
}
