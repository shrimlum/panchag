package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/config"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/rashifal"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/season"
	"github.com/shrimlum/panchang/internal/shadbala"
	"github.com/shrimlum/panchang/internal/telemetry"
)

func main() {
	_ = config.LoadDotEnv(".env") // optional local .env; real env wins

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err.Error())
		os.Exit(1)
	}
	log.Info("starting", cfg.LogAttrs()...)

	otelShutdown, err := telemetry.Setup(context.Background(), telemetry.Config{
		Enabled:     cfg.OTelEnabled,
		ServiceName: cfg.OTelServiceName,
		Endpoint:    cfg.OTelEndpoint,
		Insecure:    cfg.OTelInsecure,
	})
	if err != nil {
		log.Error("otel", "err", err.Error())
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := otelShutdown(ctx); err != nil {
			log.Error("otel shutdown", "err", err.Error())
		}
	}()

	eph, backend, err := openEphemeris(cfg)
	if err != nil {
		log.Error("ephemeris", "err", err.Error())
		os.Exit(1)
	}
	defer func() { _ = eph.Close() }()

	panchangBase := &panchang.Service{Eph: eph}
	sk := &sankranti.Service{Eph: eph}
	panchangBase.Sankranti = sk

	computeCache, redisStore, err := openComputeCache(cfg, log)
	if err != nil {
		log.Warn("compute cache disabled", "err", err.Error())
	}
	defer func() {
		if redisStore != nil {
			_ = redisStore.Close()
		}
	}()

	var panchangPort panchang.Backend = panchangBase
	var panchangHTTP panchang.DailyComputer = panchangBase
	if computeCache != nil {
		cached := &panchang.CachedService{Service: panchangBase, Cache: computeCache}
		panchangPort = cached
		panchangHTTP = cached
	}

	festSvc, err := openFestival(cfg, panchangPort)
	if err != nil {
		log.Error("festivals", "err", err.Error())
		os.Exit(1)
	}
	muhurtaBase := &muhurta.Service{Eph: eph}
	var muhurtaPort muhurta.DailyComputer = muhurtaBase
	if computeCache != nil {
		muhurtaPort = &muhurta.CachedService{Service: muhurtaBase, Cache: computeCache}
	}
	electCat, err := openElectional(cfg)
	if err != nil {
		log.Error("electional", "err", err.Error())
		os.Exit(1)
	}
	placesSvc, err := openPlaces(cfg)
	if err != nil {
		log.Error("places", "err", err.Error())
		os.Exit(1)
	}

	bsSvc, err := bs.LoadDefault(".")
	if err != nil {
		log.Warn("bs calendar disabled", "err", err.Error())
	}

	eclipseSvc := &eclipse.Service{Eph: eph}
	kundaliSvc := &kundali.Service{Eph: eph}
	electSvc := &electional.Service{
		Daily: muhurtaPort, Panchang: panchangPort, Eph: eph, Catalog: electCat,
		Eclipse: eclipseSvc, ScanTimeout: cfg.RequestTimeout,
	}
	if bsSvc != nil {
		electSvc.BS = bsSvc
	}

	var validator auth.Validator
	if !cfg.AuthDisabled {
		validator, err = auth.NewOIDCValidator(auth.FromConfig(cfg))
		if err != nil {
			log.Error("auth", "err", err.Error())
			os.Exit(1)
		}
	} else {
		log.Warn("AUTH_DISABLED=true; /v1 is open (dev only)")
	}

	srv := api.NewServer(api.Deps{
		Panchang:     panchangHTTP,
		Festival:     festSvc,
		Muhurta:      muhurtaPort,
		Electional:   electSvc,
		Planets:      &planets.Service{Eph: eph, Sankranti: sk},
		Sankranti:    sk,
		BS:           bsSvc,
		Eclipse:      eclipseSvc,
		Kundali:      kundaliSvc,
		Places:       placesSvc,
		Timezone:     placesSvc.Timezone,
		Shadbala:     &shadbala.Service{Eph: eph, Charts: kundaliSvc, Sankranti: sk},
		Ashtakavarga: &ashtakavarga.Service{Charts: kundaliSvc},
		Match:        &match.Service{Charts: kundaliSvc},
		Rashifal:     &rashifal.Service{Eph: eph},
		Season:       season.NewService(eph),
		Cache:        openCache(cfg),
		Opts: api.Options{
			MaxBodyBytes:    cfg.MaxBodyBytes,
			MaxInflight:     cfg.MaxInflight,
			MaxRangeDays:    cfg.MaxRangeDays,
			RequestTimeout:  cfg.RequestTimeout,
			RateLimitPerMin: cfg.RateLimitPerMin,
			Auth:            validator,
			Ready:           readyCheck(cfg, validator, backend, festSvc),
			Logger:          log,
			OTelEnabled:     cfg.OTelEnabled,
		},
	})

	if err := serve(log, cfg, srv.Handler, backend, len(festSvc.Rules.Rules)); err != nil {
		os.Exit(1)
	}
}
