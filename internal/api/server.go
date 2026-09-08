// Package api exposes HTTP handlers for the panchang service.
package api

import (
	"log/slog"
	"net/http"

	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/cache"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/rashifal"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/season"
	"github.com/shrimlum/panchang/internal/shadbala"
)

// Deps aggregates application services for HTTP wiring.
type Deps struct {
	Panchang  panchang.DailyComputer
	Festival  *festival.Service
	Muhurta    muhurta.DailyComputer
	Electional *electional.Service
	Planets    *planets.Service
	Sankranti *sankranti.Service
	BS        *bs.Service
	Eclipse   *eclipse.Service
	Kundali   *kundali.Service
	Places    *places.Service
	Shadbala  *shadbala.Service
	Rashifal  *rashifal.Service
	Season    *season.Service
	Eph       ephemeris.Ephemeris // for ashtakavarga / match moon lookup
	Cache     *cache.TTL          // optional GET response cache
	Opts      Options
}

// Server wires HTTP routes to application services.
type Server struct {
	Deps    Deps
	Opts    Options
	Mux     *http.ServeMux
	Handler http.Handler // Mux wrapped with policy middleware (+ optional cache)
}

// NewServer constructs routes.
func NewServer(d Deps) *Server {
	s := &Server{Deps: d, Opts: d.Opts, Mux: http.NewServeMux()}
	if s.Opts.Logger == nil {
		s.Opts.Logger = slog.Default()
	}
	if s.Opts.MaxRangeDays <= 0 {
		s.Opts.MaxRangeDays = 366
	}
	s.Mux.HandleFunc("GET /health", s.handleLive)
	s.Mux.HandleFunc("GET /live", s.handleLive)
	s.Mux.HandleFunc("GET /ready", s.handleReady)
	s.Mux.HandleFunc("GET /v1/license", s.handleLicense)
	s.Mux.HandleFunc("GET /v1/panchang/daily", s.handleDailyPanchang)
	s.Mux.HandleFunc("GET /v1/festivals", s.handleFestivalsDay)
	s.Mux.HandleFunc("GET /v1/festivals/month", s.handleFestivalsMonth)
	s.Mux.HandleFunc("GET /v1/muhurta/daily", s.handleMuhurtaDaily)
	s.Mux.HandleFunc("GET /v1/muhurta/for", s.handleMuhurtaFor)
	s.Mux.HandleFunc("GET /v1/muhurta/month", s.handleMuhurtaMonth)
	s.Mux.HandleFunc("GET /v1/muhurta/purposes", s.handleMuhurtaPurposes)
	s.Mux.HandleFunc("GET /v1/events", s.handleEvents)
	s.Mux.HandleFunc("GET /v1/sankranti", s.handleSankranti)
	s.Mux.HandleFunc("GET /v1/calendar/ad-to-bs", s.handleAdToBS)
	s.Mux.HandleFunc("GET /v1/calendar/bs-to-ad", s.handleBSToAD)
	s.Mux.HandleFunc("GET /v1/calendar/bs/year", s.handleBSYear)
	s.Mux.HandleFunc("GET /v1/calendar/bs/month", s.handleBSMonth)
	s.Mux.HandleFunc("GET /v1/calendar/bs-adjustments", s.handleBSAdjustments)
	s.Mux.HandleFunc("GET /v1/eclipses", s.handleEclipses)
	s.Mux.HandleFunc("POST /v1/kundali", s.handleKundali)
	s.Mux.HandleFunc("POST /v1/dasha/vimshottari", s.handleVimshottari)
	s.Mux.HandleFunc("GET /v1/places/search", s.handlePlacesSearch)
	s.Mux.HandleFunc("GET /v1/places/timezone", s.handlePlacesTimezone)
	s.Mux.HandleFunc("POST /v1/shadbala", s.handleShadbala)
	s.Mux.HandleFunc("POST /v1/ashtakavarga", s.handleAshtakavarga)
	s.Mux.HandleFunc("POST /v1/match", s.handleMatch)
	s.Mux.HandleFunc("GET /v1/rashifal/daily", s.handleRashifalDaily)
	s.Mux.HandleFunc("GET /v1/rashifal/weekly", s.handleRashifalWeekly)
	s.Mux.HandleFunc("GET /v1/rashifal/monthly", s.handleRashifalMonthly)
	s.Mux.HandleFunc("GET /v1/rashifal/yearly", s.handleRashifalYearly)
	s.Mux.HandleFunc("GET /v1/seasons", s.handleSeasons)
	inner := http.Handler(s.Mux)
	if d.Cache != nil {
		inner = d.Cache.Middleware(inner)
	}
	s.Handler = s.wrap(inner)
	return s
}
