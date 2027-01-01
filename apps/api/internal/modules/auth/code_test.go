package auth

import (
	"encoding/base32"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var rfcSecret = []byte("12345678901234567890")

// RFC 6238 Appendix B, the SHA-1 rows. The RFC prints 8 digits; a code of 6 digits is their last 6.
func TestCodeMatchesTheVectorsOfRFC6238(t *testing.T) {
	cases := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, c := range cases {
		require.Equal(t, c.want, codeAt(rfcSecret, c.unix/30), c.unix)
		step, ok := matchCode(rfcSecret, c.want, time.Unix(c.unix, 0))
		require.True(t, ok, c.unix)
		require.Equal(t, c.unix/30, step)
	}
}

func TestCodeAllowsOneStepOnEachSide(t *testing.T) {
	now := time.Unix(1111111111, 0)
	step := now.Unix() / 30
	for _, offset := range []int64{-1, 0, 1} {
		got, ok := matchCode(rfcSecret, codeAt(rfcSecret, step+offset), now)
		require.True(t, ok, offset)
		require.Equal(t, step+offset, got, "the caller stores the step of the code, not of the clock")
	}
	for _, offset := range []int64{-2, 2} {
		_, ok := matchCode(rfcSecret, codeAt(rfcSecret, step+offset), now)
		require.False(t, ok, offset)
	}
}

func TestWrongFormOfACodeDoesNotMatch(t *testing.T) {
	now := time.Unix(59, 0)
	for _, code := range []string{"", "28708", "2870822", "94287082", "28708a", " 287082"} {
		_, ok := matchCode(rfcSecret, code, now)
		require.False(t, ok, "%q", code)
	}
}

func TestNewSecondFactorSecretIsRandomAndAsLongAsSHA1(t *testing.T) {
	secret := newFactorSecret()
	require.Len(t, secret, 20)
	require.NotEqual(t, secret, newFactorSecret())
}

func TestOtpauthAddressEscapesIssuerAndAccount(t *testing.T) {
	const issuer, account = "HRIS: Contoh & Co", "bds?x=1#/y"
	address := otpauthURL(issuer, account, rfcSecret)
	require.NotContains(t, address, " ")
	require.NotContains(t, address, "+", "some authenticators show a plus as it is")

	parsed, err := url.Parse(address)
	require.NoError(t, err)
	require.Equal(t, "otpauth", parsed.Scheme)
	require.Equal(t, "totp", parsed.Host)
	require.Empty(t, parsed.Fragment)

	// One literal colon separates the issuer from the account.
	before, after, found := strings.Cut(strings.TrimPrefix(parsed.EscapedPath(), "/"), ":")
	require.True(t, found)
	for escaped, want := range map[string]string{before: issuer, after: account} {
		require.NotContains(t, escaped, ":")
		got, err := url.PathUnescape(escaped)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}

	query := parsed.Query()
	require.Equal(t, issuer, query.Get("issuer"))
	require.Equal(t, "SHA1", query.Get("algorithm"))
	require.Equal(t, "6", query.Get("digits"))
	require.Equal(t, "30", query.Get("period"))
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(query.Get("secret"))
	require.NoError(t, err)
	require.Equal(t, rfcSecret, secret)
}
