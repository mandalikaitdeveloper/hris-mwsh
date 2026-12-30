package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTenRecoveryCodesAreDistinctAndEasyToType(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		codes := newRecoveryCodes()
		require.Len(t, codes, 10)
		for _, code := range codes {
			require.Regexp(t, `^[A-HJKMNP-Z2-9]{5}-[A-HJKMNP-Z2-9]{5}$`, code)
			require.False(t, seen[code], "a code repeats")
			seen[code] = true
		}
	}
	// With 20 000 random characters, each of the 31 shows up.
	used := map[rune]bool{}
	for code := range seen {
		for _, r := range strings.ReplaceAll(code, "-", "") {
			used[r] = true
		}
	}
	require.Len(t, used, 31)
}

func TestRecoveryCodeHashIgnoresSpacesDashesAndCapitals(t *testing.T) {
	key := []byte("test-key-of-the-server-32-bytes!")
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("ABCDE23456"))
	want := mac.Sum(nil)

	for _, typed := range []string{"ABCDE-23456", "abcde23456", " abcde 23456 ", "AbCdE--234-56", "abcde\t23456\n"} {
		require.Equal(t, want, hashRecoveryCode(key, typed), "%q", typed)
	}
	require.NotEqual(t, want, hashRecoveryCode(key, "ABCDE-23457"))
	require.NotEqual(t, want, hashRecoveryCode([]byte("another-key-of-the-server-32-by!"), "ABCDE-23456"))
}
