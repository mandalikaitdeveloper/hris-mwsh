package auth

import (
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

var threeLetters = regexp.MustCompile(`^[a-z]{3}$`)

func none(string) bool { return false }

func takenOf(names ...string) func(string) bool {
	return func(name string) bool { return slices.Contains(names, name) }
}

// inOrder tells whether the three letters stand in this order in the letters of the name.
func inOrder(username, letters string) bool {
	next := 0
	for i := 0; i < len(letters) && next < len(username); i++ {
		if letters[i] == username[next] {
			next++
		}
	}
	return next == len(username)
}

// AC27.
func TestUsernameComesFromTheName(t *testing.T) {
	first, ok := newUsername("Budi Santoso", none)
	require.True(t, ok)
	require.Equal(t, "bus", first)

	second, ok := newUsername("Budi Santoso", takenOf(first))
	require.True(t, ok)
	require.NotEqual(t, first, second)
	require.Regexp(t, threeLetters, second)
	require.True(t, inOrder(second, "budisantoso"), second)
	require.Equal(t, byte('b'), second[0])
}

// BR21, AC27.
func TestUsernameComesFromTheWordsOfTheName(t *testing.T) {
	for _, tc := range []struct {
		name  string
		taken []string
		want  string
	}{
		{name: "Budi", want: "bud"},
		{name: "Budi Santoso", want: "bus"},
		{name: "Budi Santoso Wijaya", want: "bsw"},
		{name: "Al", want: "ala"}, // two letters only: they stay at the start
		{name: "Al", taken: []string{"ala"}, want: "alb"},
		{name: "O", want: "oaa"},
		{name: "O", taken: []string{"oaa"}, want: "oab"},
		{name: "A Budi", want: "abu"},
		{name: "Nur'aini Putri", want: "nup"},
		{name: "Éka-Sari Dewi", want: "esd"},
		{name: "  budi   santo ", want: "bus"},
		{name: "M. Rizky", want: "mri"},
		{name: "Siti Nur Aisyah Putri", want: "sna"},
		{name: "Budi Santoso", taken: []string{"bus"}, want: "bua"},
		{name: "Budi", taken: []string{"bud"}, want: "bui"},
		{name: "Asep Suparman", want: "asp"}, // the form "ass" and the next one "asu" are offensive
	} {
		got, ok := newUsername(tc.name, takenOf(tc.taken...))
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, got, "%q, taken %v", tc.name, tc.taken)
	}
}

// BR21: after the form of the rule, two letters of the first word with one of the last word, then the first letter
// with two letters of the last word.
func TestTheOtherChoicesKeepTheFirstLetterAndUseTheLastWord(t *testing.T) {
	got := slices.Collect(usernames("Budi Santo"))
	require.Equal(t, []string{
		"bus", "bua", "bun", "but", "buo",
		"bsa", "bsn", "bst", "bso", "ban", "bat", "bao", "bnt", "bno", "bto",
		"bud",
	}, got[:16])
}

// AC27.
func TestOnlyThreeSmallLettersAreAUsername(t *testing.T) {
	require.True(t, validUsername("bds"))
	for _, name := range []string{"bd1", "bdss", "b s", "bd", "BDS", "bdé", "bds\n", ""} {
		require.False(t, validUsername(name), "%q", name)
	}
}

func TestAccentsBecomePlainLetters(t *testing.T) {
	got, ok := newUsername("Éñç Ö", none)
	require.True(t, ok)
	require.Equal(t, "enc", got)
}

func TestNameOrderComesFirstThenTheOtherCombinations(t *testing.T) {
	all := slices.Collect(usernames("Budi Santoso"))
	firstOther := slices.IndexFunc(all, func(u string) bool { return !inOrder(u, "budisantoso") })
	firstLater := slices.IndexFunc(all, func(u string) bool { return u[0] != 'b' })
	require.Positive(t, firstLater)
	require.Positive(t, firstOther)
	for _, u := range all[:firstLater] {
		require.True(t, inOrder(u, "budisantoso"), u)
	}
	for _, u := range all[firstOther:] {
		require.False(t, inOrder(u, "budisantoso"), "%s comes after another combination", u)
	}
}

func TestCandidatesNeverRepeatAndCoverEveryAllowedName(t *testing.T) {
	for _, name := range []string{"Budi Santoso", "Aaaaa Aaaa", "Al", ""} {
		seen := map[string]bool{}
		for u := range usernames(name) {
			require.Regexp(t, threeLetters, u)
			require.False(t, seen[u], "%s repeats for %q", u, name)
			seen[u] = true
		}
		require.Len(t, seen, 26*26*26-len(offensive), name)
	}
}

func TestShortNameStillGetsAUsername(t *testing.T) {
	for _, name := range []string{"Al", "A.", "", "123", "李"} {
		got, ok := newUsername(name, none)
		require.True(t, ok, name)
		require.Regexp(t, threeLetters, got)

		again, ok := newUsername(name, none)
		require.True(t, ok)
		require.Equal(t, got, again, "the walk has one order")
	}
}

func TestOffensiveWordIsNeverAUsername(t *testing.T) {
	require.NotEmpty(t, offensive)
	for word := range offensive {
		require.Regexp(t, threeLetters, word)
	}
	got, ok := newUsername("Asu", none)
	require.True(t, ok)
	require.NotEqual(t, "asu", got)
	for u := range usernames("Asep Suparman") {
		require.NotContains(t, offensive, u)
	}
}

func TestNoUsernameIsLeft(t *testing.T) {
	_, ok := newUsername("Budi Santoso", func(string) bool { return true })
	require.False(t, ok)
}
