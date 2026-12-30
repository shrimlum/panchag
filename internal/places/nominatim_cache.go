package places

import (
	"strconv"
	"strings"
	"time"
)

const (
	defaultNominatimCacheTTL = time.Hour
	defaultNominatimCacheMax = 512
)

type nominatimCacheEntry struct {
	places  []Place
	expires time.Time
}

func nominatimCacheKey(query string, limit int) string {
	return strings.ToLower(strings.TrimSpace(query)) + "|" + strconv.Itoa(limit)
}

func (n *Nominatim) cacheGet(key string) ([]Place, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cache == nil {
		return nil, false
	}
	e, ok := n.cache[key]
	if !ok || time.Now().After(e.expires) {
		if ok {
			delete(n.cache, key)
		}
		return nil, false
	}
	return clonePlaces(e.places), true
}

func (n *Nominatim) cachePut(key string, places []Place) {
	ttl := n.CacheTTL
	if ttl <= 0 {
		ttl = defaultNominatimCacheTTL
	}
	max := n.CacheMax
	if max <= 0 {
		max = defaultNominatimCacheMax
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cache == nil {
		n.cache = make(map[string]nominatimCacheEntry)
	}
	if len(n.cache) >= max {
		now := time.Now()
		for k, v := range n.cache {
			if now.After(v.expires) {
				delete(n.cache, k)
			}
			if len(n.cache) < max {
				break
			}
			delete(n.cache, k)
			break
		}
	}
	n.cache[key] = nominatimCacheEntry{
		places:  clonePlaces(places),
		expires: time.Now().Add(ttl),
	}
}

func clonePlaces(in []Place) []Place {
	if in == nil {
		return nil
	}
	out := make([]Place, len(in))
	copy(out, in)
	return out
}
