package electional_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func chaturmasStub2026() stubPanchang {
	sun := func(month time.Month, day int) time.Time {
		return time.Date(2026, month, day, 0, 30, 0, 0, time.UTC)
	}
	return stubPanchang{byDate: map[string]*panchang.DailyResult{
		"2026-07-25": dailyResult("2026-07-25", 4, 11, sun(7, 25)),
		"2026-11-20": dailyResult("2026-11-20", 8, 11, sun(11, 20)),
	}}
}

func marriageRequest(date time.Time) electional.ForRequest {
	return electional.ForRequest{
		Location: domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		Date:     date, Purpose: "marriage", Ayanamsa: ephemeris.AyanamsaLahiri,
	}
}

// gatedPanchang blocks the first scan call until release closes, then honours ctx.
type gatedPanchang struct {
	stubPanchang
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

func (g *gatedPanchang) Udaya(ctx context.Context, req panchang.DailyRequest) (*panchang.UdayaResult, error) {
	g.once.Do(func() {
		close(g.entered)
		<-g.release
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pd, err := g.Daily(ctx, req)
	if err != nil {
		return nil, err
	}
	return &panchang.UdayaResult{Sunrise: pd.Sunrise, Tithi: pd.Tithi, LunarMonth: pd.LunarMonth}, nil
}

func TestChaturmasScanSurvivesFirstCallerDisconnect(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	gate := &gatedPanchang{
		stubPanchang: chaturmasStub2026(),
		entered:      make(chan struct{}), release: make(chan struct{}),
	}
	svc.Panchang = gate
	req := marriageRequest(time.Date(2026, 9, 10, 0, 0, 0, 0, time.UTC))

	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan struct{})
	go func() {
		defer close(first)
		_, _ = svc.For(ctx, req)
	}()
	<-gate.entered
	second := make(chan error, 1)
	go func() {
		_, err := svc.For(context.Background(), req)
		second <- err
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	close(gate.release)
	if err := <-second; err != nil {
		t.Fatalf("second caller failed after the first disconnected: %v", err)
	}
	<-first
}

func TestChaturmasScanHasDeadline(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	svc.ScanTimeout = 20 * time.Millisecond
	gate := &gatedPanchang{
		stubPanchang: chaturmasStub2026(),
		entered:      make(chan struct{}), release: make(chan struct{}),
	}
	svc.Panchang = gate
	time.AfterFunc(100*time.Millisecond, func() { close(gate.release) })
	_, err := svc.For(context.Background(), marriageRequest(time.Date(2026, 9, 10, 0, 0, 0, 0, time.UTC)))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err=%v want deadline exceeded", err)
	}
}

// Nearby callers share cached bounds, but their sunrises differ slightly.
func TestChaturmasFirstDayIgnoresSunriseOffsetBetweenNeighbours(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	stub := chaturmasStub2026()
	svc.Panchang = stub
	req := marriageRequest(time.Date(2026, 7, 25, 0, 0, 0, 0, time.UTC))
	req.Purpose = "griha_pravesh" // marriage is stopped earlier by its lunar-month gate
	if _, err := svc.For(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	first := *stub.byDate["2026-07-25"]
	first.Sunrise = first.Sunrise.Add(-100 * time.Millisecond)
	stub.byDate["2026-07-25"] = &first
	req.Location.Longitude += 0.0004
	res, err := svc.For(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(res.GateReasons, "chaturmas forbidden") {
		return
	}
	t.Fatalf("eligible=%v reasons=%v; Devshayani itself must be in Chaturmas", res.Eligible, res.GateReasons)
}

type polarPanchang struct{ stubPanchang }

func (p polarPanchang) Udaya(_ context.Context, req panchang.DailyRequest) (*panchang.UdayaResult, error) {
	if req.Date.Month() == time.June {
		return nil, domain.ErrNoSunrise
	}
	return &panchang.UdayaResult{}, nil
}

func TestChaturmasHighLatitudeIsExplicitlyUnsupported(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	svc.Panchang = polarPanchang{chaturmasStub2026()}
	_, err := svc.For(context.Background(), marriageRequest(time.Date(2026, 9, 10, 0, 0, 0, 0, time.UTC)))
	if !errors.Is(err, electional.ErrHighLatitude) {
		t.Fatalf("err=%v want ErrHighLatitude", err)
	}
}
