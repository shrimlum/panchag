package api

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/places"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/rashifal"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/season"
	"github.com/shrimlum/panchang/internal/shadbala"
)

// FestivalFinder is the festival HTTP port.
type FestivalFinder interface {
	Day(ctx context.Context, req festival.DayRequest) (*festival.DayResult, error)
	Month(ctx context.Context, req festival.MonthRequest) (*festival.MonthResult, error)
}

// ElectionalFinder is the electional muhurta HTTP port.
type ElectionalFinder interface {
	For(ctx context.Context, req electional.ForRequest) (*electional.ForResult, error)
	Month(ctx context.Context, req electional.MonthRequest) (*electional.MonthResult, error)
	Purposes() []electional.PurposeSummary
}

// PlanetEvents finds planetary events in a range.
type PlanetEvents interface {
	Events(ctx context.Context, req planets.RangeRequest) ([]planets.Event, error)
}

// SankrantiFinder finds the next solar ingress.
type SankrantiFinder interface {
	NextIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*sankranti.Ingress, error)
}

// BSCalendar is the Bikram Sambat calendar port.
type BSCalendar interface {
	FromAD(ad time.Time) (bs.Date, error)
	ToAD(d bs.Date) (time.Time, error)
	YearOverview(year int) (*bs.YearView, error)
	MonthGrid(year, month int) (*bs.MonthView, error)
	Adjustments() *bs.AdjustmentBook
}

// EclipseFinder finds eclipses for a location/range.
type EclipseFinder interface {
	Find(ctx context.Context, req eclipse.FindRequest) ([]eclipse.Eclipse, error)
}

// ChartCaster casts a janma kundali.
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// ShadbalaComputer computes shadbala for a birth chart.
type ShadbalaComputer interface {
	Compute(ctx context.Context, req shadbala.Request) (*shadbala.Result, error)
}

// AshtakavargaComputer computes ashtakavarga for a birth chart.
type AshtakavargaComputer interface {
	Compute(ctx context.Context, req kundali.Request) (*ashtakavarga.Result, error)
}

// MatchComputer scores Ashta Koota for two birth charts.
type MatchComputer interface {
	Compute(ctx context.Context, boy, girl kundali.Request) (*match.Result, error)
}

// PlaceFinder searches place names.
type PlaceFinder interface {
	Search(ctx context.Context, req places.SearchRequest) ([]places.Place, error)
}

// RashifalReader computes rashifal summaries.
type RashifalReader interface {
	Daily(ctx context.Context, req rashifal.Request) (*rashifal.Result, error)
	Weekly(ctx context.Context, req rashifal.Request) (*rashifal.Result, error)
	Monthly(ctx context.Context, req rashifal.Request) (*rashifal.Result, error)
	Yearly(ctx context.Context, req rashifal.Request) (*rashifal.Result, error)
}

// SeasonFinder returns tropical season crossings for a year.
type SeasonFinder interface {
	ForYear(ctx context.Context, req season.YearRequest) (*season.YearResult, error)
}
