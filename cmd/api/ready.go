package main

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/config"
	"github.com/shrimlum/panchang/internal/festival"
)

// readyCheck builds the readiness probe from the wired startup dependencies.
func readyCheck(cfg config.Config, validator auth.Validator, backend string, festSvc *festival.Service) func() error {
	return func() error {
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
}
