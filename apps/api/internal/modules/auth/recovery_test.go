package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// AC55 (BR39): 15 characters of 31 are 74 bits.
func TestTenRecoveryCodesAreDistinctAndEasyToType(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		codes := newRecoveryCodes()
		require.Len(t, codes, 10)
		for _, code := range codes {
			require.Regexp(t, `^[A-HJKMNP-Z2-9]{5}(-[A-HJKMNP-Z2-9]{5}){2}$`, code)
			require.False(t, seen[code], "a code repeats")
			seen[code] = true
		}
	}
	// With 30 000 random characters, each of the 31 shows up.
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
	mac.Write([]byte("ABCDE23456FGHJK"))
	want := mac.Sum(nil)

	for _, typed := range []string{
		"ABCDE-23456-FGHJK", "abcde23456fghjk", " abcde 23456 fghjk ", "AbCdE--234-56-fgHJK", "abcde\t23456\nfghjk\n",
	} {
		require.Equal(t, want, hashRecoveryCode(key, typed), "%q", typed)
	}
	require.NotEqual(t, want, hashRecoveryCode(key, "ABCDE-23456-FGHJM"))
	require.NotEqual(t, want, hashRecoveryCode([]byte("another-key-of-the-server-32-by!"), "ABCDE-23456-FGHJK"))
}
