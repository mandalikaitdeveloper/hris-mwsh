package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed" // the list of common passwords is part of the binary
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

// The password policy of BR16. Lengths count characters, not bytes.
const (
	minPasswordOnly   = 15
	minWithFactor     = 8
	maxPasswordLength = 128

	maxEqualInRow    = 3 // a fourth equal character makes a password easy to guess
	maxCountInRow    = 3 // the same for letters and digits that count up or down
	maxKeysInRow     = 4 // the same for neighbours of one keyboard row
	minCommonLetters = 8
	minNameAnywhere  = 4 // a shorter name word counts only as a whole run of letters
	minNameWord      = 3 // a still shorter one never counts, except the next case
	minNonLatinName  = 2 // a word with a letter outside the Latin script counts anywhere from this length
)

var keyboardRows = []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}

// factors says whether the Account has a second factor, which decides the shortest password (BR16).
type factors int

const (
	passwordOnly factors = iota
	withSecondFactor
)

// passwordReason says why a new password is refused. The empty value means that it is accepted.
type passwordReason string

const (
	passwordTooShort    passwordReason = "too_short"
	passwordTooLong     passwordReason = "too_long"
	passwordMissingKind passwordReason = "missing_kind"
	passwordTooSimple   passwordReason = "too_simple"
	passwordHasName     passwordReason = "has_name"
	passwordTooCommon   passwordReason = "too_common"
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

// checkPassword applies BR16 to a new password. names are the username, the display name, and the name of the
// Employee: texts that the password must not hold. The order of the checks is the order of the reasons.
func checkPassword(password string, has factors, names []string) passwordReason {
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
	case len(missingKinds(password)) > 0:
		return passwordMissingKind
	case tooSimple(password):
		return passwordTooSimple
	case holdsName(password, names):
		return passwordHasName
	case isCommon(password):
		return passwordTooCommon
	}
	return ""
}

// PasswordAccepted tells whether BR16 accepts a password for an Account without a second factor, the strictest
// case. The test of the seed asks it for the password of the seed people.
func PasswordAccepted(password string, names ...string) bool {
	return checkPassword(password, passwordOnly, names) == ""
}

// missingKinds names, in Indonesian, each kind of character that the password does not hold. A symbol is each
// character that is no letter and no digit, a space too.
func missingKinds(password string) []string {
	var small, capital, digit, symbol bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			small = true
		case unicode.IsUpper(r):
			capital = true
		case unicode.IsDigit(r):
			digit = true
		case !unicode.IsLetter(r):
			symbol = true
		}
	}
	var missing []string
	for _, kind := range []struct {
		found bool
		name  string
	}{{small, "huruf kecil"}, {capital, "huruf besar"}, {digit, "angka"}, {symbol, "simbol"}} {
		if !kind.found {
			missing = append(missing, kind.name)
		}
	}
	return missing
}

// tooSimple finds a repeated character, a count such as abcd or 4321, and a walk along a keyboard row. Capitals
// make no difference.
func tooSimple(password string) bool {
	lower := strings.ToLower(password)
	runes := []rune(lower)
	for i := 0; i+maxEqualInRow < len(runes); i++ {
		if inSteps(runes[i:i+maxEqualInRow+1], 0) {
			return true
		}
	}
	for i := 0; i+maxCountInRow < len(runes); i++ {
		if counts(runes[i : i+maxCountInRow+1]) {
			return true
		}
	}
	return walksKeyboard(lower)
}

// inSteps tells whether each character is step code points after the one before it.
func inSteps(run []rune, step rune) bool {
	for i := 1; i < len(run); i++ {
		if run[i]-run[i-1] != step {
			return false
		}
	}
	return true
}

// counts tells whether a run of letters a to z, or of digits, counts up or down.
func counts(run []rune) bool {
	low, high := min(run[0], run[len(run)-1]), max(run[0], run[len(run)-1])
	inOneSet := low >= 'a' && high <= 'z' || low >= '0' && high <= '9'
	return inOneSet && (inSteps(run, 1) || inSteps(run, -1))
}

func walksKeyboard(lower string) bool {
	for _, row := range keyboardRows {
		back := []byte(row)
		slices.Reverse(back)
		for _, keys := range []string{row, string(back)} {
			for i := 0; i+maxKeysInRow < len(keys); i++ {
				if strings.Contains(lower, keys[i:i+maxKeysInRow+1]) {
					return true
				}
			}
		}
	}
	return false
}

// holdsName looks for the words of the names, without a difference of capitals, accents, or apostrophes.
func holdsName(password string, names []string) bool {
	plain := plainText(password)
	joined := strings.Map(dropApostrophe, plain)
	notLetter := func(r rune) bool { return !unicode.IsLetter(r) }
	// An apostrophe joins the parts of a name, but it also still ends a run of letters.
	runs := append(strings.FieldsFunc(plain, notLetter), strings.FieldsFunc(joined, notLetter)...)
	for _, name := range names {
		for _, word := range passwordWords(name) {
			length := utf8.RuneCountInString(word)
			anywhere := minNameAnywhere
			if strings.ContainsFunc(word, func(r rune) bool { return !unicode.Is(unicode.Latin, r) }) {
				anywhere = minNonLatinName
			}
			switch {
			case length >= anywhere && strings.Contains(joined, word):
				return true
			case length == minNameWord && slices.Contains(runs, word):
				return true
			}
		}
	}
	return false
}

// plainText gives a name and a password the form in which they are compared: small letters without accents and
// other marks. The last step composes again, so a length counts characters.
func plainText(text string) string {
	bare := strings.Map(func(r rune) rune {
		if unicode.IsMark(r) {
			return -1
		}
		return r
	}, norm.NFD.String(text))
	return norm.NFC.String(strings.ToLower(bare))
}

// dropApostrophe removes the apostrophe and the signs that people type for it. Two of them are letters to Unicode.
func dropApostrophe(r rune) rune {
	switch r {
	case '\'', '‘', '’', 'ʻ', 'ʼ':
		return -1
	}
	return r
}

// passwordWords splits a name as nameWords does, but keeps the letters of every script (BR16).
func passwordWords(name string) []string {
	var words []string
	for _, part := range strings.FieldsFunc(plainText(name), func(r rune) bool {
		return unicode.IsSpace(r) || r == '-' || r == '.'
	}) {
		word := strings.Map(func(r rune) rune {
			if !unicode.IsLetter(r) {
				return -1
			}
			return dropApostrophe(r)
		}, part)
		if word != "" {
			words = append(words, word)
		}
	}
	return words
}

// isCommon looks up the password, and also its letters alone, so "Password!2026" is as common as "password".
func isCommon(password string) bool {
	lower := strings.ToLower(password)
	if _, common := commonPasswords[lower]; common {
		return true
	}
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, lower)
	_, common := commonPasswords[letters]
	return common && utf8.RuneCountInString(letters) >= minCommonLetters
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
