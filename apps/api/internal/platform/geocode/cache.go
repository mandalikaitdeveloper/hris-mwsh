package geocode

import (
	"slices"
	"sync"
	"time"
)

const (
	cacheSize = 200
	cacheLife = 24 * time.Hour
)

type kept struct {
	places []Place
	at     time.Time
}

// cache keeps the answers of this process in memory (ADR 0029). The mutex guards the map only, never a call (C02).
type cache struct {
	mu      sync.Mutex
	entries map[string]kept
	now     func() time.Time
}

func newCache() *cache {
	return &cache{entries: make(map[string]kept, cacheSize), now: time.Now}
}

// get returns a copy, so a caller cannot change the kept answer.
func (c *cache) get(query string) ([]Place, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[query]
	if !ok || c.now().Sub(entry.at) >= cacheLife {
		return nil, false
	}
	return slices.Clone(entry.places), true
}

// put keeps a copy. A new text in a full cache takes the place of the oldest answer.
func (c *cache) put(query string, places []Place) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[query]; !ok && len(c.entries) >= cacheSize {
		oldest, at := "", time.Time{}
		for text, entry := range c.entries {
			if at.IsZero() || entry.at.Before(at) {
				oldest, at = text, entry.at
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[query] = kept{places: slices.Clone(places), at: c.now()}
}
