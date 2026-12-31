package api

import (
	"log/slog"
	"net/http"

	"github.com/shrimlum/panchang/gen/panchang/v1/panchangv1connect"
	"github.com/shrimlum/panchang/internal/cache"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
)

// Deps aggregates application ports for HTTP wiring (concretes live in cmd/api).
type Deps struct {
	Panchang     panchang.DailyComputer
	Festival     FestivalFinder
	Muhurta      muhurta.DailyComputer
	Electional   ElectionalFinder
	Planets      PlanetEvents
	Sankranti    SankrantiFinder
	BS           BSCalendar
	Eclipse      EclipseFinder
	Kundali      ChartCaster
	Places       PlaceFinder
	Timezone     places.TimezoneLookup // optional; for PlacesService.LookupTimezone
	Shadbala     ShadbalaComputer
	Ashtakavarga AshtakavargaComputer
	Match        MatchComputer
	Rashifal     RashifalReader
	Season       SeasonFinder
	Cache        *cache.TTL // optional; unused for Connect POSTs (Redis compute cache remains)
	Opts         Options
}

// Server wires HTTP routes to application services.
type Server struct {
	Deps    Deps
	Opts    Options
	Mux     *http.ServeMux
	Handler http.Handler // Mux wrapped with policy middleware
}

// NewServer constructs routes (probes + Connect RPC services).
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

	path, h := panchangv1connect.NewMetaServiceHandler(&metaService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewPlacesServiceHandler(&placesService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewPanchangServiceHandler(&panchangService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewMuhurtaServiceHandler(&muhurtaService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewEventsServiceHandler(&eventsService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewCalendarServiceHandler(&calendarService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewChartServiceHandler(&chartService{s: s})
	s.Mux.Handle(path, h)
	path, h = panchangv1connect.NewRashifalServiceHandler(&rashifalService{s: s})
	s.Mux.Handle(path, h)

	inner := http.Handler(s.Mux)
	// HTTP GET TTL cache does not apply to Connect (POST). Leave hook for future
	// procedure+request hashing; Redis compute cache still covers panchang/muhurta.
	_ = d.Cache
	s.Handler = s.wrap(inner)
	return s
}
