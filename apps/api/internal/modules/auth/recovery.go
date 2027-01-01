package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"strings"
	"unicode"
)

const (
	recoveryCodeCount = 10 // BR5
	// Three groups of five of the 31 letters are 74 bits (BR39).
	recoveryCodeGroups = 3
	recoveryGroupSize  = 5
	// No 0, O, 1, I, or L: a person copies the code by hand from paper.
	recoveryAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

// newRecoveryCodes returns the codes of one Account. The person sees them once; the table holds their hashes.
func newRecoveryCodes() []string {
	codes := make([]string, 0, recoveryCodeCount)
	seen := map[string]bool{}
	for len(codes) < recoveryCodeCount {
		groups := make([]string, recoveryCodeGroups)
		for i := range groups {
			groups[i] = randomLetters(recoveryGroupSize)
		}
		code := strings.Join(groups, "-")
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	return codes
}

// randomLetters draws each letter with the same chance: a byte above the last full round of the alphabet is
// thrown away, else the first letters would come more often.
func randomLetters(count int) string {
	const limit = 256 - 256%len(recoveryAlphabet)
	out := make([]byte, 0, count)
	var b [1]byte
	for len(out) < count {
		_, _ = rand.Read(b[:]) // never fails
		if int(b[0]) < limit {
			out = append(out, recoveryAlphabet[int(b[0])%len(recoveryAlphabet)])
		}
	}
	return string(out)
}

// hashRecoveryCode takes the code as a person typed it: spaces, dashes, and capitals do not matter. A code is short,
// so the hash needs a key of the server; a copy of the table alone does not allow guessing.
func hashRecoveryCode(serverKey []byte, typed string) []byte {
	plain := strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, typed)
	mac := hmac.New(sha256.New, serverKey)
	_, _ = mac.Write([]byte(plain)) // a hash never fails to write
	return mac.Sum(nil)
}
