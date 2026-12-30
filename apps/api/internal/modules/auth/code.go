package auth

// The 6-digit code of an authenticator app: TOTP of RFC 6238.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 default; authenticator apps expect SHA-1, and HMAC-SHA-1 is not broken
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	codeDigits        = 6
	codeModulus       = 1_000_000 // 10 to the power of codeDigits
	stepSeconds       = 30
	stepTolerance     = 1  // steps on each side, for the clock of the phone
	factorSecretBytes = 20 // the length of an HMAC-SHA-1 key, as RFC 4226 recommends
)

// newFactorSecret returns the secret of a new second factor. The caller seals it before it stores it.
func newFactorSecret() []byte {
	secret := make([]byte, factorSecretBytes)
	_, _ = rand.Read(secret) // never fails
	return secret
}

// codeAt returns the code of one time step, with the dynamic truncation of RFC 4226.
func codeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step)) //nolint:gosec // a step of a time after 1970 is positive
	_, _ = mac.Write(counter[:])                         // a hash never fails to write
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", codeDigits, value%codeModulus)
}

// matchCode returns the time step of the code. The caller stores it and refuses a step that is not after the stored
// one, so a code works once. When two steps give the same code, the later one wins for the same reason. Each step is
// compared in constant time, and no match ends the loop early.
func matchCode(secret []byte, code string, now time.Time) (step int64, ok bool) {
	nowStep := now.Unix() / stepSeconds
	for candidate := nowStep - stepTolerance; candidate <= nowStep+stepTolerance; candidate++ {
		if subtle.ConstantTimeCompare([]byte(codeAt(secret, candidate)), []byte(code)) == 1 {
			step, ok = candidate, true
		}
	}
	return step, ok
}

// otpauthURL is the address that an authenticator app reads, also as a QR code. It holds the secret: never log it.
func otpauthURL(issuer, account string, secret []byte) string {
	query := url.Values{
		"secret":    {base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)},
		"issuer":    {issuer},
		"algorithm": {"SHA1"},
		"digits":    {fmt.Sprint(codeDigits)},
		"period":    {fmt.Sprint(stepSeconds)},
	}
	return "otpauth://totp/" + escapePart(issuer) + ":" + escapePart(account) + "?" + percentSpaces(query.Encode())
}

// escapePart also escapes the colon, which separates the issuer from the account.
func escapePart(text string) string { return percentSpaces(url.QueryEscape(text)) }

// percentSpaces replaces the plus of a space: some authenticators show it as it is. A real plus is already %2B.
func percentSpaces(escaped string) string { return strings.ReplaceAll(escaped, "+", "%20") }
