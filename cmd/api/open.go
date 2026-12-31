package main

import (
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/shrimlum/panchang/internal/config"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
)

func openPlaces(cfg config.Config) (*places.Service, error) {
	tz, err := places.NewTZF()
	if err != nil {
		return nil, err
	}
	return &places.Service{
		Geocoder: places.NewNominatim(cfg.NominatimUserAgent, cfg.NominatimTimeout),
		Timezone: tz,
	}, nil
}

func openFestival(cfg config.Config, p panchang.Backend) (*festival.Service, error) {
	path := cfg.FestivalRules
	if path == "" {
		path = festival.DefaultRulesPath(cfg.FestivalRulesDir)
	}
	col, err := festival.Load(path)
	if err != nil {
		return nil, err
	}
	return &festival.Service{Rules: col, Panchang: p}, nil
}

func openElectional(cfg config.Config) (*electional.Catalog, error) {
	path := cfg.ElectionalRules
	if path == "" {
		path = filepath.Join(cfg.ElectionalRulesDir, "purposes.tsv")
	}
	return electional.LoadTSV(path)
}

func openEphemeris(cfg config.Config) (ephemeris.Ephemeris, string, error) {
	path := cfg.SEEphePath
	if path == "" {
		if cfg.RequireSwiss {
			return nil, "", fmt.Errorf("SE_EPHE_PATH required when REQUIRE_SWISS=true")
		}
		slog.Warn("SE_EPHE_PATH unset; using fake ephemeris (dev only)")
		return fake.New(), "fake", nil
	}
	e, err := swe.Open(path)
	if err != nil {
		if cfg.RequireSwiss {
			return nil, "", fmt.Errorf("swiss ephemeris: %w", err)
		}
		slog.Warn("swiss ephemeris unavailable; falling back to fake", "err", err.Error())
		return fake.New(), "fake", nil
	}
	return e, "swiss_ephemeris", nil
}
