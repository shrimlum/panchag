package places

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultNominatimURL = "https://nominatim.openstreetmap.org/search"

// defaultUserAgent is sent when none is configured. Operators should set their own.
const defaultUserAgent = "panchang-api (+https://github.com/shrimlum/panchag)"

// Nominatim is an OpenStreetMap Nominatim geocoder (usage policy: max 1 req/s, identify app).
type Nominatim struct {
	BaseURL   string
	UserAgent string
	HTTP      *http.Client

	CacheTTL time.Duration
	CacheMax int

	mu       sync.Mutex
	lastCall time.Time
	cache    map[string]nominatimCacheEntry
}

// NewNominatim constructs a client. userAgent must identify your application per OSM policy.
// timeout <= 0 defaults to 15s.
func NewNominatim(userAgent string, timeout time.Duration) *Nominatim {
	if userAgent == "" {
		userAgent = defaultUserAgent
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	n := &Nominatim{
		BaseURL:   defaultNominatimURL,
		UserAgent: userAgent,
		CacheTTL:  defaultNominatimCacheTTL,
		CacheMax:  defaultNominatimCacheMax,
		cache:     make(map[string]nominatimCacheEntry),
	}
	n.HTTP = &http.Client{
		Timeout:   timeout,
		Transport: httpTransport(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return n.checkRedirect(req, via)
		},
	}
	return n
}

func (n *Nominatim) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return fmt.Errorf("nominatim: too many redirects")
	}
	base, err := url.Parse(n.BaseURL)
	if err != nil || base.Host == "" {
		return fmt.Errorf("nominatim: invalid base URL")
	}
	if req.URL.Host != "" && !strings.EqualFold(req.URL.Host, base.Host) {
		return fmt.Errorf("nominatim: redirect to disallowed host %q", req.URL.Host)
	}
	return nil
}

type nominatimHit struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	Type        string `json:"type"`
	Class       string `json:"class"`
	Address     struct {
		City         string `json:"city"`
		Town         string `json:"town"`
		Village      string `json:"village"`
		Municipality string `json:"municipality"`
		State        string `json:"state"`
		Country      string `json:"country"`
	} `json:"address"`
}

// Search implements Geocoder.
func (n *Nominatim) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	ck := nominatimCacheKey(query, limit)
	if places, ok := n.cacheGet(ck); ok {
		return places, nil
	}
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
	n.cachePut(ck, out)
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
