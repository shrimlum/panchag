package muhurta

import "time"

// WindowRule configures Choghadiya-based window recommendation.
type WindowRule struct {
	PreferChoghadiya   []string
	ForbidCore         []string
	ForbidVela         bool
	ForbidGandaMool    bool
	ForbidVinchudo     bool
	RequirePanchakaRah bool
	BoostWindows       []string
	PreferHoraLords    []string
	PreferLagnaSigns   []string
	RequireAuspTara    bool
}

// RecommendedWindow is one scored interval after subtracting avoid periods.
type RecommendedWindow struct {
	Start        time.Time `json:"start_time"`
	End          time.Time `json:"end_time"`
	StartLocal   string    `json:"start_local,omitempty"`
	EndLocal     string    `json:"end_local,omitempty"`
	Score        int       `json:"score"`
	MatchedRules []string  `json:"matched_rules"`
	Choghadiya   string    `json:"choghadiya,omitempty"`
	HoraLord     string    `json:"hora_lord,omitempty"`
	LagnaSign    string    `json:"lagna_sign,omitempty"`
}

const defaultGoodWindowsLimit = 10

// DefaultDailyRule is the generic intraday rule (Amrit/Shubh/Labh minus Rahu etc.).
func DefaultDailyRule() WindowRule {
	return WindowRule{
		PreferChoghadiya: []string{"Amrit", "Shubh", "Labh"},
		ForbidCore: []string{
			"Rahu Kalam", "Yamaganda", "Gulika", "Dur Muhurtam",
		},
		ForbidVela:         true,
		ForbidGandaMool:    true,
		ForbidVinchudo:     true,
		RequirePanchakaRah: true,
		BoostWindows: []string{
			"Abhijit", "Vijaya Muhurta", "Amrit Kalam", "Brahma Muhurta",
			"Sarvartha Siddhi Yoga", "Godhuli Muhurta",
		},
		PreferHoraLords: []string{"Jupiter", "Venus", "Mercury", "Sun", "Moon"},
	}
}
