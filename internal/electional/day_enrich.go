package electional

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

func (s *Service) enrichSnapshot(ctx context.Context, rule PurposeRule, req ForRequest, loc *time.Location, snap DaySnapshot, ec *EvalContext) (DaySnapshot, error) {
	out := snap
	date := domain.CivilDateUTC(req.Date, loc)
	if rule.ForbidChaturmas {
		if ec != nil && ec.Chaturmas != nil {
			out.Chaturmas = InChaturmas(date, *ec.Chaturmas)
		} else if chaturmasScanNeeded(req.Date, req.Date) {
			y, _, _ := req.Date.Date()
			b, err := s.chaturmasBounds(ctx, req, y)
			if err != nil {
				return out, err
			}
			out.Chaturmas = InChaturmas(date, b)
		}
	}
	if rule.ForbidEclipseSutak && ec != nil {
		next := snap.NextSunrise
		if next.IsZero() {
			next = snap.Sunrise.Add(24 * time.Hour)
		}
		out.EclipseSutak = DayOverlapsSutak(snap.Sunrise, next, ec.SutakIntervals)
	}
	if RuleNeedsEphemeris(rule) && s.Eph != nil {
		cf, err := CombustAtSunrise(ctx, s.Eph, snap.Sunrise, req.Location, req.Ayanamsa)
		if err != nil {
			return out, err
		}
		out.ShukraCombust = cf.Shukra
		out.GuruCombust = cf.Guru
	}
	return out, nil
}
