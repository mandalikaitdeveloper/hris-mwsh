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
	// 8 composed characters, but 16 runes as typed: too short for an Account without a factor.
	require.Equal(t, passwordTooShort, checkPassword(strings.Repeat("e\u0301", 8), passwordOnly))
	// 15 composed characters, typed with 30 runes, are long enough.
	require.Empty(t, checkPassword(strings.Repeat("e\u0301", 15), passwordOnly))
	// 128 composed characters stay inside the longest length although the typed text has more runes.
	require.Empty(t, checkPassword(strings.Repeat("e\u0301", 128), passwordOnly))
}
