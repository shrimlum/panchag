package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shrimlum/panchang/internal/config"
)

// serve runs the HTTP server until it fails or a shutdown signal arrives.
// Failures are logged here; a non-nil error means the process should exit 1.
func serve(log *slog.Logger, cfg config.Config, handler http.Handler, backend string, festivalRules int) error {
	writeTimeout := cfg.WriteTimeout
	if minWrite := cfg.RequestTimeout + 5*time.Second; minWrite > writeTimeout {
		writeTimeout = minWrite
	}
	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr, "ephemeris", backend, "festival_rules", festivalRules)
		errCh <- httpSrv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err.Error())
			return err
		}
	case sig := <-sigCh:
		log.Info("shutdown signal", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Error("shutdown", "err", err.Error())
			return err
		}
	}
	return nil
}
