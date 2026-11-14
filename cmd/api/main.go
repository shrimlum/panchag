package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/cache"
	"github.com/shrimlum/panchang/internal/computecache"
	computecacheredis "github.com/shrimlum/panchang/internal/computecache/redis"
	"github.com/shrimlum/panchang/internal/config"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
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
		Eclipse: eclipseSvc,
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

	ready := func() error {
		if !cfg.AuthDisabled && validator == nil {
			return fmt.Errorf("auth not configured")
		}
		if cfg.RequireSwiss && backend != "swiss_ephemeris" {
			return fmt.Errorf("swiss ephemeris required")
		}
		if festSvc == nil || festSvc.Rules == nil || len(festSvc.Rules.Rules) == 0 {
			return fmt.Errorf("festival rules not loaded")
		}
		return nil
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
			Ready:           ready,
			Logger:          log,
			OTelEnabled:     cfg.OTelEnabled,
		},
	})

	writeTimeout := cfg.WriteTimeout
	if minWrite := cfg.RequestTimeout + 5*time.Second; minWrite > writeTimeout {
		writeTimeout = minWrite
	}
	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr, "ephemeris", backend, "festival_rules", len(festSvc.Rules.Rules))
		errCh <- httpSrv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err.Error())
			os.Exit(1)
		}
	case sig := <-sigCh:
		log.Info("shutdown signal", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Error("shutdown", "err", err.Error())
			os.Exit(1)
		}
	}
}

func openCache(cfg config.Config) *cache.TTL {
	if cfg.CacheTTL <= 0 {
		return nil
	}
	return cache.NewTTL(cfg.CacheTTL, cfg.CacheMaxEntries)
}

func openComputeCache(cfg config.Config, log *slog.Logger) (*computecache.CacheAside, *computecacheredis.Store, error) {
	if !cfg.ComputeCacheEnabled {
		return nil, nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RedisDialTimeout)
	defer cancel()

	var store *computecacheredis.Store
	var err error
	if addrs := computecacheredis.ParseAddrs(cfg.RedisClusterAddrs); len(addrs) > 0 {
		store, err = computecacheredis.OpenCluster(ctx, addrs, cfg.RedisDialTimeout)
		if err != nil {
			return nil, nil, err
		}
		log.Info("compute cache", "backend", "redis-cluster", "nodes", len(addrs))
	} else if cfg.RedisURL != "" {
		store, err = computecacheredis.Open(ctx, cfg.RedisURL, cfg.RedisDialTimeout)
		if err != nil {
			return nil, nil, err
		}
		log.Info("compute cache", "backend", "redis")
	} else {
		return nil, nil, fmt.Errorf("compute cache enabled but REDIS_URL and REDIS_CLUSTER_ADDRS unset")
	}
	ttl := cfg.ComputeCacheTTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &computecache.CacheAside{
		Store: store,
		Codec: computecache.GobCodec{},
		TTL:   ttl,
	}, store, nil
}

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
