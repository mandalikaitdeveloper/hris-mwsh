package auth

// A username is exactly three letters a to z, made from the full name (BR21). There are only 17 576 of them, so a
// name often gets one that does not come from its letters.

import (
	"iter"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const usernameLength = 3

// offensive holds three-letter words and abbreviations, Indonesian and English, that no person gets as a name.
var offensive = map[string]struct{}{
	// Indonesian
	"anj": {}, "asu": {}, "bbi": {}, "bgs": {}, "bjg": {}, "bkp": {}, "bol": {}, "cok": {}, "cuk": {}, "gbl": {},
	"itl": {}, "jbt": {}, "jnc": {}, "kmp": {}, "knt": {}, "kon": {}, "mek": {}, "mmk": {}, "ngt": {}, "pki": {},
	"ppk": {}, "tae": {}, "tai": {}, "tll": {}, "tpk": {},
	// English
	"ass": {}, "cnt": {}, "cum": {}, "dck": {}, "dic": {}, "dik": {}, "fag": {}, "fap": {}, "fck": {}, "fku": {},
	"fuc": {}, "fuk": {}, "hoe": {}, "jap": {}, "jew": {}, "jiz": {}, "kkk": {}, "kys": {}, "nig": {}, "pee": {},
	"poo": {}, "sex": {}, "sht": {}, "slt": {}, "stf": {}, "std": {}, "suk": {}, "tit": {}, "vag": {}, "wtf": {},
}

// validUsername tells whether a text has the form of a username. The database has the same check.
func validUsername(name string) bool {
	if len(name) != usernameLength {
		return false
	}
	return strings.Trim(name, "abcdefghijklmnopqrstuvwxyz") == ""
}

// newUsername returns the first candidate that nobody has. It returns false when each one is taken.
func newUsername(fullName string, taken func(string) bool) (string, bool) {
	for candidate := range usernames(fullName) {
		if !taken(candidate) {
			return candidate, true
		}
	}
	return "", false
}

// usernames yields each allowed username once, in one order: first the letters of the name in their order, the ones
// that start with its first letter before the others, then each remaining combination from aaa to zzz.
func usernames(fullName string) iter.Seq[string] {
	return func(yield func(string) bool) {
		seen := map[string]bool{}
		offer := func(candidate string) bool {
			if _, bad := offensive[candidate]; bad || seen[candidate] {
				return true
			}
			seen[candidate] = true
			return yield(candidate)
		}
		if ordered(nameLetters(fullName), offer) {
			allCombinations(offer)
		}
	}
}

// nameLetters keeps the letters a to z of the name. The decomposed form splits an accented letter into the plain
// letter and its accent, which is then dropped.
func nameLetters(fullName string) string {
	return strings.Map(func(r rune) rune {
		if r < 'a' || r > 'z' {
			return -1
		}
		return r
	}, strings.ToLower(norm.NFD.String(fullName)))
}

// ordered offers each choice of three letters in the order of the name. It returns false when offer asks to stop.
func ordered(letters string, offer func(string) bool) bool {
	for i := 0; i < len(letters); i++ {
		for j := i + 1; j < len(letters); j++ {
			for k := j + 1; k < len(letters); k++ {
				if !offer(string([]byte{letters[i], letters[j], letters[k]})) {
					return false
				}
			}
		}
	}
	return true
}

func allCombinations(offer func(string) bool) {
	for a := byte('a'); a <= 'z'; a++ {
		for b := byte('a'); b <= 'z'; b++ {
			for c := byte('a'); c <= 'z'; c++ {
				if !offer(string([]byte{a, b, c})) {
					return
				}
			}
		}
	}
}
