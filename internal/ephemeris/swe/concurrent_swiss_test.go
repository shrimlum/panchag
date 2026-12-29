//go:build cgo && swiss

package swe_test

import (
	"context"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

func TestConcurrentMixedAyanamsaMatchesSerial(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eph.Close()

	jd := ephemeris.TimeToJulianDay(time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC))
	bodies := []ephemeris.Body{ephemeris.Sun}
	want := map[ephemeris.Ayanamsa]float64{}
	for _, aya := range []ephemeris.Ayanamsa{ephemeris.AyanamsaLahiri, ephemeris.AyanamsaRaman} {
		pos, err := eph.Positions(context.Background(), jd, aya, bodies)
		if err != nil {
			t.Fatal(err)
		}
		want[aya] = pos[0].Longitude
	}
	if math.Abs(want[ephemeris.AyanamsaLahiri]-want[ephemeris.AyanamsaRaman]) < 0.1 {
		t.Fatalf("fixture ayanamsas too close: %+v", want)
	}

	var wg sync.WaitGroup
	errCh := make(chan string, 64)
	for i := 0; i < 32; i++ {
		for _, aya := range []ephemeris.Ayanamsa{ephemeris.AyanamsaLahiri, ephemeris.AyanamsaRaman} {
			wg.Add(1)
			go func(aya ephemeris.Ayanamsa) {
				defer wg.Done()
				for n := 0; n < 50; n++ {
					pos, err := eph.Positions(context.Background(), jd, aya, bodies)
					if err != nil {
						errCh <- err.Error()
						return
					}
					if math.Abs(pos[0].Longitude-want[aya]) > 1e-6 {
						errCh <- "ayanamsa drifted under concurrency"
						return
					}
				}
			}(aya)
		}
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}
