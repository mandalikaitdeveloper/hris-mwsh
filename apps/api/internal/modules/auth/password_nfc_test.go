package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// One text has a composed and a decomposed form, and a keyboard chooses which one it sends.
const (
	composed   = "caf\u00e9"  // é is one rune
	decomposed = "cafe\u0301" // e and a combining accent
)

func TestBothFormsOfOneTextAreTheSamePassword(t *testing.T) {
	p := newPasswords(1)
	for _, c := range []struct{ name, set, typed string }{
		{"set composed, typed decomposed", composed, decomposed},
		{"set decomposed, typed composed", decomposed, composed},
	} {
		stored, err := p.hash(t.Context(), c.set+" sekali lagi")
		require.NoError(t, err)

		ok, _, err := p.verify(t.Context(), c.typed+" sekali lagi", stored)

		require.NoError(t, err)
		require.True(t, ok, c.name)
	}
}

func TestTheLengthCountsAfterTheNormalization(t *testing.T) {
	const capital, pair = "E\u03011-", "e\u0301a" // 3 and 2 composed characters
	// 7 composed characters, but 10 runes as typed: too short also with a factor.
	require.Equal(t, passwordTooShort, checkPassword(capital+pair+pair, withSecondFactor, nil))
	// 15 composed characters, typed with 22 runes, are long enough.
	require.Empty(t, checkPassword(capital+strings.Repeat(pair, 6), passwordOnly, nil))
	// 128 composed characters stay inside the longest length although the typed text has more runes.
	require.Empty(t, checkPassword(capital+strings.Repeat(pair, 62)+"e\u0301", passwordOnly, nil))
}
