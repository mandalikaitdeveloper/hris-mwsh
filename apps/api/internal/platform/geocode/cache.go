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

// answer is what one call gave: the places of a text, or the address of a point.
type answer struct {
	places  []Place
	address Address
}

// clone returns a copy that shares no slice.
func (a answer) clone() answer {
	a.places, a.address.Names = slices.Clone(a.places), slices.Clone(a.address.Names)
	return a
}

type kept struct {
	answer answer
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
func (c *cache) get(key string) (answer, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || c.now().Sub(entry.at) >= cacheLife {
		return answer{}, false
	}
	return entry.answer.clone(), true
}

// put keeps a copy. A new question in a full cache takes the place of the oldest answer.
func (c *cache) put(key string, found answer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; !ok && len(c.entries) >= cacheSize {
		oldest, at := "", time.Time{}
		for other, entry := range c.entries {
			if at.IsZero() || entry.at.Before(at) {
				oldest, at = other, entry.at
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[key] = kept{answer: found.clone(), at: c.now()}
}
