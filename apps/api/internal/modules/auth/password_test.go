package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// AC22 and BR16. Each case shows a reason or its near miss.
func TestPasswordPolicy(t *testing.T) {
	budi := []string{"bus", "Budi Santoso"}
	cases := []struct {
		name     string
		password string
		factors  factors
		names    []string
		want     passwordReason
	}{
		{"14 characters without a factor", "Kuda-laut-bir1", passwordOnly, nil, passwordTooShort},
		{"15 characters without a factor", "Kuda-laut-biru1", passwordOnly, nil, ""},
		{"7 characters with a factor", "Kud-a1b", withSecondFactor, nil, passwordTooShort},
		{"8 characters with a factor", "Kud-a1bz", withSecondFactor, nil, ""},
		{"128 characters", "Kuda-1au" + strings.Repeat("kuda-lau", 15), passwordOnly, nil, ""},
		{"129 characters", "Kuda-1au" + strings.Repeat("kuda-lau", 15) + "t", passwordOnly, nil, passwordTooLong},
		{"128 characters of more bytes", "É1-" + strings.Repeat("éèê", 41) + "é-", passwordOnly, nil, ""},
		{"129 characters of more bytes", "É1-" + strings.Repeat("éèê", 42), passwordOnly, nil, passwordTooLong},
		{"8 characters of more bytes", "É1-ééè", withSecondFactor, nil, passwordTooShort},

		{"no small letter", "KUDA-LAUT-BIRU1", passwordOnly, nil, passwordMissingKind},
		{"no capital letter", "kuda-laut-biru1", passwordOnly, nil, passwordMissingKind},
		{"no digit", "Kuda-laut-birux", passwordOnly, nil, passwordMissingKind},
		{"no symbol", "Kudalautbiru123x", passwordOnly, nil, passwordMissingKind},
		{"a space is a symbol", "Kuda laut biru 1", passwordOnly, nil, ""},
		{"an accented letter is a small letter", "KUDA-é-LAUT-BIRU1", passwordOnly, nil, ""},
		{"an accented letter is no symbol", "Kudaélautébiru1", passwordOnly, nil, passwordMissingKind},

		{"4 equal characters", "Kuda-laut-1-zzzz", passwordOnly, nil, passwordTooSimple},
		{"4 equal characters with capitals", "Aaaaa-bbbb-cccc-1", passwordOnly, nil, passwordTooSimple},
		{"3 equal characters", "Kuda-laut-1-zzZ", passwordOnly, nil, ""},
		{"4 letters up", "Kuda-laut-1-AbCd", passwordOnly, nil, passwordTooSimple},
		{"4 letters down", "Kuda-laut-1-dcba", passwordOnly, nil, passwordTooSimple},
		{"3 letters up", "Kuda-laut-1-abc", passwordOnly, nil, ""},
		{"4 digits up", "Sepeda-12345-biru", passwordOnly, nil, passwordTooSimple},
		{"4 digits down", "Sepeda-4321-biru", passwordOnly, nil, passwordTooSimple},
		{"a turn is no count", "Sepeda-1232-biru", passwordOnly, nil, ""},
		{"5 keys of the top row", "Kuda-laut-1-Qwert", passwordOnly, nil, passwordTooSimple},
		{"5 keys backwards", "Kuda-laut-1-lkjhg", passwordOnly, nil, passwordTooSimple},
		{"5 keys of the bottom row", "Kuda-laut-1-vbnm,zxcvb", passwordOnly, nil, passwordTooSimple},
		{"4 keys", "Kuda-laut-1-qwer", passwordOnly, nil, ""},

		{"a name word", "Kopi-Santoso-77", passwordOnly, budi, passwordHasName},
		{"a name word inside a word", "Kopi-xsantosox-77", passwordOnly, budi, passwordHasName},
		{"a name word with accents", "Kopi-Sántoso-77", passwordOnly, budi, passwordHasName},
		{"a name with accents", "Kopi-Rene-laut-77", passwordOnly, []string{"René"}, passwordHasName},
		{"a username as a word", "Bus-kota-biru-7", passwordOnly, budi, passwordHasName},
		{"a username inside a word", "Robust-kota-7x-ya", passwordOnly, budi, ""},
		{"a username inside another word", "Kota-mambusuk-7", passwordOnly, budi, ""},
		{"a word of 4 letters anywhere", "Kota-mambusuk-7", passwordOnly, []string{"busu"}, passwordHasName},
		{"a count inside a word", "Kota-burstunder-7", passwordOnly, nil, passwordTooSimple}, // r, s, t, u
		{"a word of 2 letters", "Al-kota-biru-777x", passwordOnly, []string{"Al"}, ""},

		{"common", "Passwordpassword1!", passwordOnly, nil, passwordTooCommon},
		{"common letters with a factor", "Password!2026", withSecondFactor, nil, passwordTooCommon},
		{"common letters under 8", "Qazwsx!2026", withSecondFactor, nil, ""},

		{"kinds come before simple", "aaaaaaaaaaaaaaaa", passwordOnly, nil, passwordMissingKind},
		{"simple comes before name", "Santoso-aaaa-77x", passwordOnly, budi, passwordTooSimple},
		{"name comes before common", "Password!2026-80", passwordOnly, []string{"Password"}, passwordHasName},
	}
	for _, c := range cases {
		require.Equal(t, c.want, checkPassword(c.password, c.factors, c.names), c.name)
	}
}

// BR16: a password holds no own name, in any script. A word counts by its characters.
func TestPasswordHoldsNoOwnName(t *testing.T) {
	cases := []struct {
		name     string
		password string
		own      string
		want     passwordReason
	}{
		{"a letter without a decomposed form", "Kopi-Møller-77", "Møller", passwordHasName},
		{"a slashed letter in capitals", "Kopi-MØLLER-7a", "møller", passwordHasName},
		{"a stroked letter", "Kopi-łukasz-77A", "Łukasz", passwordHasName},
		{"an accented word of 3", "Kopi-eka-laut-7", "Éka", passwordHasName},
		{"an accent only in the password", "Kopi-Éka-laut-7", "Eka", passwordHasName},
		{"a word of 3 inside a word", "Kopi-mereka-77A", "Éka", ""},
		{"an apostrophe on neither side", "Kopi-Nuraini-77", "Nur'aini", passwordHasName},
		{"an apostrophe on both sides", "Kopi-Nur'aini-77", "Nur'aini", passwordHasName},
		{"a typographic apostrophe", "Kopi-Nur’aini-77", "Nurʼaini", passwordHasName},
		{"an apostrophe still ends a run", "Kopi'Bus-laut-7", "BUS", passwordHasName},
		{"two Han characters inside a word", "Kopi-x李明x-77a", "李明", passwordHasName},
		{"one Han character", "Kopi-李-laut-77a", "李", ""},
		{"a Hangul syllable is one character", "Kopi-김-laut-77a", "김", ""},
		{"two Hangul syllables", "Kopi-x민준x-77a", "민준", passwordHasName},
		{"vowel signs on both sides", "Kopi-अनीता-77a", "अनीता", passwordHasName},
		{"a word of 1 letter", "Kopi-o-laut-77A", "O", ""},
		{"a word of 2 Latin letters", "Kopi-Al-laut-77", "Al", ""},
		{"a username inside a word", "Robust-kota-7x", "BUS", ""},
	}
	for _, c := range cases {
		require.Equal(t, c.want, checkPassword(c.password, withSecondFactor, []string{c.own}), c.name)
	}
}

// The message names only what is missing.
func TestMissingKindMessage(t *testing.T) {
	for password, want := range map[string]string{
		"kuda-laut-biru1": "Tambahkan huruf besar.",
		"Kuda-laut-birux": "Tambahkan angka.",
		"kuda-laut-birux": "Tambahkan huruf besar dan angka.",
		"kudalautbiruxxy": "Tambahkan huruf besar, angka, dan simbol.",
		"123456789098765": "Tambahkan huruf kecil, huruf besar, dan simbol.",
	} {
		refused, ok := errors.AsType[*passwordError](newPasswordError(password, passwordOnly, nil))
		require.True(t, ok, password)
		require.Equal(t, want, refused.message(), password)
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
