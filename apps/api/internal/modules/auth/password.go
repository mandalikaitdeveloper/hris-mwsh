package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed" // the list of common passwords is part of the binary
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

// The password policy of BR16. Lengths count characters, not bytes.
const (
	minPasswordOnly   = 15
	minWithFactor     = 8
	maxPasswordLength = 128
)

// factors says whether the Account has a second factor, which decides the shortest password (BR16).
type factors int

const (
	passwordOnly factors = iota
	withSecondFactor
)

// passwordReason says why a new password is refused. The empty value means that it is accepted.
type passwordReason string

const (
	passwordTooShort  passwordReason = "too_short"
	passwordTooLong   passwordReason = "too_long"
	passwordTooCommon passwordReason = "too_common"
)

// common_passwords.txt holds one password per line, in small letters.
//
//go:embed common_passwords.txt
var commonPasswordList string

var commonPasswords = lineSet(commonPasswordList)

func lineSet(text string) map[string]struct{} {
	set := map[string]struct{}{}
	for line := range strings.Lines(text) {
		set[strings.TrimRight(line, "\r\n")] = struct{}{}
	}
	return set
}

// normalize gives one text one form (NIST SP 800-63B-4 §3.1.1.2). Only checkPassword, hash, and verify call it,
// each on its own input, so no caller of them can forget it.
func normalize(password string) string { return norm.NFC.String(password) }

// checkPassword applies BR16 to a new password. There is no rule about character kinds.
func checkPassword(password string, has factors) passwordReason {
	password = normalize(password)
	shortest := minPasswordOnly
	if has == withSecondFactor {
		shortest = minWithFactor
	}
	length := utf8.RuneCountInString(password)
	switch {
	case length < shortest:
		return passwordTooShort
	case length > maxPasswordLength:
		return passwordTooLong
	}
	if _, common := commonPasswords[strings.ToLower(password)]; common {
		return passwordTooCommon
	}
	return ""
}

const (
	saltBytes = 16
	keyBytes  = 32
	// The limits refuse a damaged row that would cost the process its memory (KiB) or its CPU.
	maxMemory, maxTime, maxThreads = 256 * 1024, 10, 16
)

type argonParams struct {
	memory, time uint32
	threads      uint8
}

// current follows the second recommendation of RFC 9106: 64 MiB, 3 passes, 4 lanes.
var current = argonParams{memory: 64 * 1024, time: 3, threads: 4}

var errPasswordHash = errors.New("stored password hash is not valid")

// passwords limits the parallel hashes: each one takes 64 MiB (S22).
type passwords struct {
	slots chan struct{}
	dummy string
}

func newPasswords(parallel int) *passwords {
	salt := []byte("0123456789abcdef")
	return &passwords{
		slots: make(chan struct{}, parallel),
		dummy: encode(current, salt, derive(current, "no account has this password", salt)),
	}
}

func (p *passwords) hash(ctx context.Context, password string) (string, error) {
	if err := p.acquire(ctx); err != nil {
		return "", err
	}
	defer func() { <-p.slots }()
	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt) // never fails
	return encode(current, salt, derive(current, normalize(password), salt)), nil
}

// verify checks the password. An empty stored hash means "no such account": it does the same work, so the time of
// the answer does not tell whether an account exists (S15). stale means that the hash has older parameters: after a
// correct password, the sign-in stores a new hash.
func (p *passwords) verify(ctx context.Context, password, stored string) (ok, stale bool, err error) {
	if err := p.acquire(ctx); err != nil {
		return false, false, err
	}
	defer func() { <-p.slots }()
	known := stored != ""
	if !known {
		stored = p.dummy
	}
	params, salt, want, err := decode(stored)
	if err != nil {
		return false, false, err
	}
	ok = subtle.ConstantTimeCompare(derive(params, normalize(password), salt), want) == 1 && known
	return ok, ok && params != current, nil
}

func (p *passwords) acquire(ctx context.Context) error {
	select {
	case p.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func derive(p argonParams, password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, p.time, p.memory, p.threads, keyBytes)
}

func encode(p argonParams, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.memory, p.time, p.threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

// decode reads the parameters from the text, so a change of current does not lock out an existing account.
func decode(stored string) (p argonParams, salt, key []byte, err error) {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return p, nil, nil, errPasswordHash
	}
	_, scanErr := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads)
	exact := parts[3] == fmt.Sprintf("m=%d,t=%d,p=%d", p.memory, p.time, p.threads) // no text after the numbers
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	inLimits := p.memory >= 1 && p.memory <= maxMemory && p.time >= 1 && p.time <= maxTime &&
		p.threads >= 1 && p.threads <= maxThreads
	if scanErr != nil || saltErr != nil || keyErr != nil || !exact || !inLimits || len(key) != keyBytes {
		return p, nil, nil, errPasswordHash
	}
	return p, salt, key, nil
}
