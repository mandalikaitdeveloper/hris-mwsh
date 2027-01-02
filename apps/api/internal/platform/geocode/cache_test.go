package geocode

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestACallerCannotChangeAKeptAnswer(t *testing.T) {
	c := newCache()
	places := []Place{{Label: "asli"}}
	c.put("satu", places)
	places[0].Label = "changed after put"
	first, _ := c.get("satu")
	first[0].Label = "changed after get"

	again, _ := c.get("satu")

	require.Equal(t, "asli", again[0].Label)
}

func TestTheCacheKeeps200AnswersAndDropsTheOldest(t *testing.T) {
	now := time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)
	c := newCache()
	c.now = func() time.Time { return now }
	for i := range 201 {
		now = now.Add(time.Second)
		c.put(fmt.Sprintf("tempat %d", i), nil)
	}
	// A text that is already in the cache takes no new place.
	c.put("tempat 200", nil)

	require.Len(t, c.entries, 200)
	_, ok := c.get("tempat 0")
	require.False(t, ok)
	for _, text := range []string{"tempat 1", "tempat 200"} {
		_, ok = c.get(text)
		require.True(t, ok, text)
	}
}
