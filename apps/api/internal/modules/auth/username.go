package auth

// A username is exactly three letters a to z, made from the full name (BR21). There are only 17 576 of them, so a
// name often gets one that does not come from its letters.

import (
	"iter"
	"strings"
	"unicode"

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

// FirstUsername is the username that a name gets when nobody has one yet (BR21).
func FirstUsername(fullName string) string {
	first, _ := newUsername(fullName, func(string) bool { return false })
	return first
}

// usernames yields each allowed username once, in one order: the form of the rule, then other choices that keep the
// first letter of the first word, then the letters of the name in their order, then each combination from aaa to zzz.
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
		words := nameWords(fullName)
		letters := strings.Join(words, "")
		if ruleForm(words, offer) && otherForms(words, offer) && ordered(letters, offer) && shortForms(letters, offer) {
			allCombinations(offer)
		}
	}
}

// shortForms offers, for a name of one or two letters, the usernames that keep them at the start and count up from a.
// It returns false when offer asks to stop.
func shortForms(letters string, offer func(string) bool) bool {
	if letters == "" || len(letters) >= usernameLength {
		return true
	}
	if len(letters) == usernameLength-1 {
		for c := byte('a'); c <= 'z'; c++ {
			if !offer(letters + string(c)) {
				return false
			}
		}
		return true
	}
	for b := byte('a'); b <= 'z'; b++ {
		for c := byte('a'); c <= 'z'; c++ {
			if !offer(letters + string([]byte{b, c})) {
				return false
			}
		}
	}
	return true
}

// nameWords splits the name at spaces, hyphens, and dots, and keeps the letters a to z of each word. An apostrophe
// does not split. The decomposed form splits an accented letter into the plain letter and its accent, which is then
// dropped.
func nameWords(fullName string) []string {
	var words []string
	for _, part := range strings.FieldsFunc(norm.NFD.String(fullName), func(r rune) bool {
		return unicode.IsSpace(r) || r == '-' || r == '.'
	}) {
		word := strings.Map(func(r rune) rune {
			if r < 'a' || r > 'z' {
				return -1
			}
			return r
		}, strings.ToLower(part))
		if word != "" {
			words = append(words, word)
		}
	}
	return words
}

// ruleForm offers the form of the rule, if the words have enough letters for it: the first three letters of one word,
// two letters of the first word and one of the second, or the first letter of the first three words. A first word of
// one letter takes two of the second. It returns false when offer asks to stop.
func ruleForm(words []string, offer func(string) bool) bool {
	var form string
	switch {
	case len(words) >= usernameLength:
		form = words[0][:1] + words[1][:1] + words[2][:1]
	case len(words) == 2 && len(words[0]) == 1:
		form = words[0] + words[1][:min(2, len(words[1]))]
	case len(words) == 2:
		form = words[0][:2] + words[1][:1]
	case len(words) == 1:
		form = words[0][:min(usernameLength, len(words[0]))]
	}
	return len(form) != usernameLength || offer(form)
}

// otherForms offers the choices of a name of two words or more that keep its first letter and use the last word: two
// letters of the first word and a later letter of the last word, then the first letter and two letters of the last
// word in their order. It returns false when offer asks to stop.
func otherForms(words []string, offer func(string) bool) bool {
	if len(words) < 2 {
		return true
	}
	first, last := words[0], words[len(words)-1]
	if len(first) > 1 {
		for i := 1; i < len(last); i++ {
			if !offer(first[:2] + last[i:i+1]) {
				return false
			}
		}
	}
	for i := 0; i < len(last); i++ {
		for j := i + 1; j < len(last); j++ {
			if !offer(first[:1] + last[i:i+1] + last[j:j+1]) {
				return false
			}
		}
	}
	return true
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
