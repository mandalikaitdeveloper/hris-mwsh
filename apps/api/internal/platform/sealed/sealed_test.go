package sealed

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	keyOne = bytes.Repeat([]byte{1}, 32)
	keyTwo = bytes.Repeat([]byte{2}, 32)
	place  = Place{Table: "second_factors", Column: "secret", ID: "row-1"}
)

func newBox(t *testing.T, current byte, keys map[byte][]byte) *Box {
	t.Helper()
	box, err := New(current, keys)
	require.NoError(t, err)
	return box
}

func TestSealedValueOpensAtItsOwnPlace(t *testing.T) {
	box := newBox(t, 1, map[byte][]byte{1: keyOne})
	value := box.Seal([]byte("contoh"), place)
	require.NotContains(t, string(value), "contoh")
	require.Equal(t, byte(1), value[0])

	plain, err := box.Open(value, place)
	require.NoError(t, err)
	require.Equal(t, []byte("contoh"), plain)
}

func TestSealUsesANewNonceEachTime(t *testing.T) {
	box := newBox(t, 1, map[byte][]byte{1: keyOne})
	first := box.Seal([]byte("contoh"), place)
	second := box.Seal([]byte("contoh"), place)
	require.NotEqual(t, first, second)
}

func TestChangedByteDoesNotOpen(t *testing.T) {
	box := newBox(t, 1, map[byte][]byte{1: keyOne})
	value := box.Seal([]byte("contoh"), place)
	for i := range value {
		changed := bytes.Clone(value)
		changed[i] ^= 1
		_, err := box.Open(changed, place)
		require.ErrorIs(t, err, ErrNotOpened, "byte %d", i)
	}
}

func TestTooShortValueDoesNotOpen(t *testing.T) {
	box := newBox(t, 1, map[byte][]byte{1: keyOne})
	for _, value := range [][]byte{nil, {1}, {1, 2, 3}} {
		_, err := box.Open(value, place)
		require.ErrorIs(t, err, ErrNotOpened)
	}
}

func TestValueMovedToAnotherPlaceDoesNotOpen(t *testing.T) {
	box := newBox(t, 1, map[byte][]byte{1: keyOne})
	value := box.Seal([]byte("contoh"), place)
	others := map[string]Place{
		"other row":    {Table: place.Table, Column: place.Column, ID: "row-2"},
		"other column": {Table: place.Table, Column: "other", ID: place.ID},
		"other table":  {Table: "other", Column: place.Column, ID: place.ID},
		// The same letters split at another border must be another place.
		"shifted border": {Table: place.Table + "s", Column: "ecret", ID: place.ID},
	}
	for name, other := range others {
		_, err := box.Open(value, other)
		require.ErrorIs(t, err, ErrNotOpened, name)
	}
}

func TestOldKeyStillOpensAfterANewKeyIsCurrent(t *testing.T) {
	old := newBox(t, 1, map[byte][]byte{1: keyOne}).Seal([]byte("old"), place)
	box := newBox(t, 2, map[byte][]byte{1: keyOne, 2: keyTwo})

	plain, err := box.Open(old, place)
	require.NoError(t, err)
	require.Equal(t, []byte("old"), plain)

	fresh := box.Seal([]byte("new"), place)
	require.Equal(t, byte(2), fresh[0])
	plain, err = box.Open(fresh, place)
	require.NoError(t, err)
	require.Equal(t, []byte("new"), plain)
}

func TestUnknownKeyNumberDoesNotOpen(t *testing.T) {
	value := newBox(t, 2, map[byte][]byte{2: keyTwo}).Seal([]byte("contoh"), place)
	// The same key under another number: only the number decides, no other key is tried.
	_, err := newBox(t, 1, map[byte][]byte{1: keyTwo}).Open(value, place)
	require.ErrorIs(t, err, ErrNotOpened)
}

func TestNewRefusesBadKeys(t *testing.T) {
	cases := map[string]struct {
		current byte
		keys    map[byte][]byte
	}{
		"no keys":            {1, nil},
		"current is missing": {2, map[byte][]byte{1: keyOne}},
		// 16 bytes would give AES-128 without a word.
		"short key": {1, map[byte][]byte{1: keyOne[:16]}},
		"long key":  {1, map[byte][]byte{1: append(bytes.Clone(keyOne), 1)}},
	}
	for name, c := range cases {
		_, err := New(c.current, c.keys)
		require.Error(t, err, name)
	}
}

func FuzzOpen(f *testing.F) {
	box, err := New(1, map[byte][]byte{1: keyOne})
	require.NoError(f, err)
	f.Add([]byte{})
	f.Add([]byte{1})
	f.Add(box.Seal([]byte("contoh"), place)[:20])
	f.Fuzz(func(t *testing.T, value []byte) {
		_, err := box.Open(value, place)
		require.ErrorIs(t, err, ErrNotOpened)
	})
}
