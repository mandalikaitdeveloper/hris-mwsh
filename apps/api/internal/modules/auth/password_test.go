package auth

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// AC22 and BR16.
func TestPasswordPolicy(t *testing.T) {
	cases := []struct {
		name     string
		password string
		factors  factors
		want     passwordReason
	}{
		{"14 characters without a factor", "kuda-laut-biru", passwordOnly, passwordTooShort},
		{"15 characters without a factor", "kuda-laut-biru1", passwordOnly, ""},
		{"7 characters with a factor", "kuda-bi", withSecondFactor, passwordTooShort},
		{"8 characters with a factor", "kuda-bir", withSecondFactor, ""},
		{"128 characters", strings.Repeat("kuda-lau", 16), passwordOnly, ""},
		{"129 characters", strings.Repeat("kuda-lau", 16) + "t", passwordOnly, passwordTooLong},
		{"128 characters of more bytes", strings.Repeat("é", 128), passwordOnly, ""},
		{"8 characters of more bytes", strings.Repeat("é", 7), withSecondFactor, passwordTooShort},
		{"common", "passwordpassword", passwordOnly, passwordTooCommon},
		{"common with other capitals", "PassWordPASSword", passwordOnly, passwordTooCommon},
		{"common with a factor", "Password123", withSecondFactor, passwordTooCommon},
		{"no rule about character kinds", "aaaaaaaaaaaaaaaaaaaaaaaaaaab", passwordOnly, ""},
	}
	for _, c := range cases {
		require.Equal(t, c.want, checkPassword(c.password, c.factors), c.name)
	}
}

func TestCommonPasswordListHoldsOnlyLinesThatCanMatch(t *testing.T) {
	require.Greater(t, len(commonPasswords), 200)
	for password := range commonPasswords {
		require.Equal(t, strings.ToLower(strings.TrimSpace(password)), password)
		require.GreaterOrEqual(t, utf8.RuneCountInString(password), minWithFactor, password)
		require.LessOrEqual(t, utf8.RuneCountInString(password), maxPasswordLength, password)
	}
}

func TestPasswordHashUsesArgon2idAndVerifies(t *testing.T) {
	p := newPasswords(2)
	stored, err := p.hash(t.Context(), "kuda-laut-biru-sekali")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(stored, "$argon2id$v=19$m=65536,t=3,p=4$"), stored)

	again, err := p.hash(t.Context(), "kuda-laut-biru-sekali")
	require.NoError(t, err)
	require.NotEqual(t, stored, again, "each hash has its own salt")

	ok, stale, err := p.verify(t.Context(), "kuda-laut-biru-sekali", stored)
	require.NoError(t, err)
	require.True(t, ok)
	require.False(t, stale)

	ok, stale, err = p.verify(t.Context(), "kuda-laut-biru-sekalj", stored)
	require.NoError(t, err)
	require.False(t, ok)
	require.False(t, stale)
}

func TestOldHashVerifiesAndIsStale(t *testing.T) {
	old := argonParams{memory: 19 * 1024, time: 2, threads: 1}
	salt := []byte("fedcba9876543210")
	stored := encode(old, salt, derive(old, "kata-sandi-lama-sekali", salt))
	p := newPasswords(1)

	ok, stale, err := p.verify(t.Context(), "kata-sandi-lama-sekali", stored)
	require.NoError(t, err)
	require.True(t, ok)
	require.True(t, stale)

	ok, stale, err = p.verify(t.Context(), "kata-sandi-lain-sekali", stored)
	require.NoError(t, err)
	require.False(t, ok)
	require.False(t, stale, "a wrong password never asks for a new hash")
}

// An unknown Account has no stored hash. Its check does the same work and never succeeds (S15).
func TestNoStoredHashNeverVerifies(t *testing.T) {
	p := newPasswords(1)
	params, _, _, err := decode(p.dummy)
	require.NoError(t, err)
	require.Equal(t, current, params)

	for _, password := range []string{"", "no account has this password"} {
		ok, stale, err := p.verify(t.Context(), password, "")
		require.NoError(t, err)
		require.False(t, ok)
		require.False(t, stale)
	}
}

func TestDamagedStoredHashIsAnError(t *testing.T) {
	valid := encode(current, []byte("0123456789abcdef"), make([]byte, keyBytes))
	damaged := []string{
		"plain text",
		strings.Replace(valid, "argon2id", "argon2i", 1),
		strings.Replace(valid, "v=19", "v=18", 1),
		strings.Replace(valid, "m=65536", "m=4194304", 1),
		strings.Replace(valid, "t=3", "t=0", 1),
		strings.Replace(valid, "t=3", "t=11", 1),
		strings.Replace(valid, "p=4", "p=17", 1),
		strings.Replace(valid, "p=4", "p=4x", 1),
		valid[:len(valid)-4],
		valid + "$more",
	}
	p := newPasswords(1)
	for _, stored := range damaged {
		ok, _, err := p.verify(t.Context(), "kuda-laut-biru-sekali", stored)
		require.ErrorIs(t, err, errPasswordHash, stored)
		require.False(t, ok)
	}
}

func TestPasswordWorkStopsWhenTheCallerLeaves(t *testing.T) {
	p := newPasswords(1)
	p.slots <- struct{}{} // another request holds the only slot
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := p.hash(ctx, "kuda-laut-biru-sekali")
	require.ErrorIs(t, err, context.Canceled)
	_, _, err = p.verify(ctx, "kuda-laut-biru-sekali", "")
	require.ErrorIs(t, err, context.Canceled)
}

func FuzzDecodePasswordHash(f *testing.F) {
	f.Add("")
	f.Add("$argon2id$v=19$m=65536,t=3,p=4$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	f.Add("$argon2id$v=19$m=-1,t=3,p=999$$")
	f.Add("$argon2id$v=19$m=65536,t=3,p=17$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	f.Fuzz(func(t *testing.T, stored string) {
		params, _, key, err := decode(stored)
		if err != nil {
			return
		}
		require.LessOrEqual(t, params.memory, uint32(maxMemory))
		require.LessOrEqual(t, params.time, uint32(maxTime))
		require.Positive(t, params.threads)
		require.LessOrEqual(t, params.threads, uint8(maxThreads))
		require.Len(t, key, keyBytes)
	})
}
