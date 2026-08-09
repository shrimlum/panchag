package places

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const defaultNominatimURL = "https://nominatim.openstreetmap.org/search"

// Nominatim is an OpenStreetMap Nominatim geocoder (usage policy: max 1 req/s, identify app).
type Nominatim struct {
	BaseURL   string
	UserAgent string
	HTTP      *http.Client

	mu       sync.Mutex
	lastCall time.Time
}

// NewNominatim constructs a client. userAgent must identify your application per OSM policy.
// timeout <= 0 defaults to 15s.
func NewNominatim(userAgent string, timeout time.Duration) *Nominatim {
	if userAgent == "" {
		userAgent = "Panchang/1.0 (https://github.com/shrimlum/panchang)"
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Nominatim{
		BaseURL:   defaultNominatimURL,
		UserAgent: userAgent,
		HTTP: &http.Client{
			Timeout:   timeout,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}
}

type nominatimHit struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	Type        string `json:"type"`
	Class       string `json:"class"`
	Address     struct {
		City        string `json:"city"`
		Town        string `json:"town"`
		Village     string `json:"village"`
		Municipality string `json:"municipality"`
		State       string `json:"state"`
		Country     string `json:"country"`
	} `json:"address"`
}

// Search implements Geocoder.
func (n *Nominatim) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	if err := n.throttle(ctx); err != nil {
		return nil, err
	}
	u, err := url.Parse(n.BaseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("format", "json")
	q.Set("addressdetails", "1")
	q.Set("limit", strconv.Itoa(limit))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", n.UserAgent)
	req.Header.Set("Accept", "application/json")

	res, err := n.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nominatim: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nominatim: status %d: %s", res.StatusCode, truncate(string(body), 200))
	}
	var hits []nominatimHit
	if err := json.Unmarshal(body, &hits); err != nil {
		return nil, fmt.Errorf("nominatim: decode: %w", err)
	}
	out := make([]Place, 0, len(hits))
	for _, h := range hits {
		lat, err1 := strconv.ParseFloat(h.Lat, 64)
		lon, err2 := strconv.ParseFloat(h.Lon, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		city := firstNonEmpty(h.Address.City, h.Address.Town, h.Address.Village, h.Address.Municipality)
		out = append(out, Place{
			DisplayName: h.DisplayName,
			Latitude:    lat,
			Longitude:   lon,
			Country:     h.Address.Country,
			State:       h.Address.State,
			City:        city,
			Type:        firstNonEmpty(h.Type, h.Class),
		})
	}
	return out, nil
}

func (n *Nominatim) throttle(ctx context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	wait := time.Second - time.Since(n.lastCall)
	if wait <= 0 {
		n.lastCall = time.Now()
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		n.lastCall = time.Now()
		return nil
	}
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
