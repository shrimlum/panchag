package electional

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

type udayaDay struct {
	Tithi      anga.Tithi
	LunarMonth anga.LunarMonth
}

type udayaComputer interface {
	Udaya(ctx context.Context, req panchang.DailyRequest) (*panchang.UdayaResult, error)
}

// loadUdayaDay returns the sunrise tithi and lunar month for a civil date.
func loadUdayaDay(
	ctx context.Context,
	panch PanchangProvider,
	loc domain.Location,
	date time.Time,
	aya ephemeris.Ayanamsa,
) (*udayaDay, error) {
	day, err := computeUdayaDay(ctx, panch, loc, date, aya)
	if errors.Is(err, domain.ErrNoSunrise) {
		return nil, fmt.Errorf("%w: %w", ErrHighLatitude, err)
	}
	return day, err
}

func computeUdayaDay(
	ctx context.Context,
	panch PanchangProvider,
	loc domain.Location,
	date time.Time,
	aya ephemeris.Ayanamsa,
) (*udayaDay, error) {
	req := panchang.DailyRequest{Location: loc, Date: date, Ayanamsa: aya}
	if u, ok := panch.(udayaComputer); ok {
		res, err := u.Udaya(ctx, req)
		if err != nil {
			return nil, err
		}
		if res == nil {
			return nil, fmt.Errorf("electional: nil udaya snapshot")
		}
		return &udayaDay{Tithi: res.Tithi, LunarMonth: res.LunarMonth}, nil
	}
	pd, err := panch.Daily(ctx, req)
	if err != nil {
		return nil, err
	}
	if pd == nil {
		return nil, fmt.Errorf("electional: nil daily panchang")
	}
	return &udayaDay{Tithi: pd.Tithi, LunarMonth: pd.LunarMonth}, nil
}
