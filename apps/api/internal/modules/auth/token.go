package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"log/slog"
)

const tokenBytes = 32

// newToken returns the token for the client and the hash for the table. The token itself is never stored.
func newToken() (token string, hash []byte) {
	raw := make([]byte, tokenBytes)
	// Never fails: it stops the process when the system has no randomness (Go 1.24 and later).
	_, _ = rand.Read(raw)
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token)
}

// hashToken needs no salt and no slow hash: a token is 256 random bits, so nobody can guess it from the hash.
// The lookup compares hashes in an index, so its time tells nothing about the token.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// Secret hides its value in every log, in %v, and in JSON output (S03). It still decodes from JSON as text. Convert
// it with string(value) only at the call that needs the value.
type Secret string

const hidden = "[hidden]"

// String hides the value from fmt.
func (Secret) String() string { return hidden }

// GoString hides the value from %#v.
func (Secret) GoString() string { return hidden }

// LogValue hides the value from slog.
func (Secret) LogValue() slog.Value { return slog.StringValue(hidden) }

// MarshalText also covers a struct that holds a Secret: the JSON log handler encodes it without LogValue.
func (Secret) MarshalText() ([]byte, error) { return []byte(hidden), nil }
