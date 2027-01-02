package location_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

func regions(text string) string { return "/regions?q=" + url.QueryEscape(text) }

// regionSearch returns a caller of the search of a region with the write key of the mode.
func regionSearch(t *testing.T, m mode) (searchApp, func(text string) []location.RegionDTO) {
	t.Helper()
	a := newSearchApp(t, withoutSearch)
	ptA := a.sessions.NewCompany(t)
	who := a.writer(t, m, ptA)
	return a, func(text string) []location.RegionDTO {
		t.Helper()
		return answer[location.RegionList](t, a.get(t, m, ptA, who, regions(text)), http.StatusOK).Items
	}
}

// AC20, BR19: a region is found by the names of its levels and by the postal code.
func TestARegionIsFoundByNameAndPostalCode(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		_, find := regionSearch(t, m)
		village, code := "34.71.05.1001", "55271"
		name := "Sosromenduran"
		sosromenduran := location.RegionDTO{
			ProvinceCode: "34", ProvinceName: "DI Yogyakarta", RegencyCode: "34.71", RegencyName: "Kota Yogyakarta",
			DistrictCode: "34.71.05", DistrictName: "Gedongtengen", VillageCode: &village, VillageName: &name,
			PostalCode: &code, TimeZone: "Asia/Jakarta",
		}
		require.Contains(t, find("55271"), sosromenduran)

		both := find("sukamaju bandung")
		require.NotEmpty(t, both)
		for _, one := range both {
			words := levelWords(one)
			for _, sent := range []string{"sukamaju", "bandung"} {
				require.True(t, slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(word, sent) }),
					"%q lacks %s", words, sent)
			}
		}

		// AC20: the district itself is a result, and comes before its villages. The capitals change nothing.
		for _, text := range []string{"gedongtengen", "GEDONGTENGEN"} {
			found := find(text)
			require.Equal(t, location.RegionDTO{
				ProvinceCode: "34", ProvinceName: "DI Yogyakarta", RegencyCode: "34.71", RegencyName: "Kota Yogyakarta",
				DistrictCode: "34.71.05", DistrictName: "Gedongtengen", TimeZone: "Asia/Jakarta",
			}, found[0])
			require.Contains(t, find(text+" sosromenduran"), sosromenduran)
		}
	})
}

// levelWords splits the names and the postal code of a result as the search text is split.
func levelWords(one location.RegionDTO) []string {
	texts := []string{one.ProvinceName, one.RegencyName, one.DistrictName}
	for _, optional := range []*string{one.VillageName, one.PostalCode} {
		if optional != nil {
			texts = append(texts, *optional)
		}
	}
	return strings.FieldsFunc(strings.ToLower(strings.Join(texts, " ")), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// The own name that starts with the first word comes first, then a district before a village, then the name.
func TestTheOrderOfTheRegions(t *testing.T) {
	_, find := regionSearch(t, companyMode)
	ownName := func(one location.RegionDTO) string {
		if one.VillageName != nil {
			return *one.VillageName
		}
		return one.DistrictName
	}

	// No own name starts with a number, so the name decides.
	var names []string
	for _, one := range find("80361") {
		names = append(names, ownName(one))
	}
	require.Equal(t, []string{"Kedonganan", "Kuta", "Legian", "Seminyak", "Tuban"}, names)

	// The district Kuta comes before the village Kuta, and both before the other villages of the district.
	for _, text := range []string{"kuta badung", "KUTA Badung"} {
		found := find(text)
		require.NotEmpty(t, found)
		require.Equal(t, "51.03.01", found[0].DistrictCode, text)
		require.Nil(t, found[0].VillageCode, text)
		rank := func(one location.RegionDTO) int {
			switch {
			case !strings.HasPrefix(strings.ToLower(ownName(one)), "kuta"):
				return 2
			case one.VillageCode != nil:
				return 1
			}
			return 0
		}
		require.True(t, slices.IsSortedFunc(found, func(a, b location.RegionDTO) int { return rank(a) - rank(b) }), text)
		require.Equal(t, 2, rank(found[len(found)-1]), "the fixture holds all three ranks")
	}
}

// S22: at most 20 results, and at most 6 words.
func TestTheLimitsOfTheRegionSearch(t *testing.T) {
	_, find := regionSearch(t, companyMode)

	require.Len(t, find("sukamaju"), 20)
	six := "gedongtengen kota yogyakarta di yogyakarta sosromenduran"
	require.NotEmpty(t, find(six+" zzzz"), "the seventh word is not used")
	require.Empty(t, find("zzzz "+six))
}

// An operator, a quote, and a pattern sign are separators, so none of them reaches the query as one.
func TestSignsInARegionSearchAreText(t *testing.T) {
	a, find := regionSearch(t, companyMode)

	for _, text := range []string{"gedong% _tengen", "gedong & !tengen", "(gedong:* | tengen)", "gedong'); DROP TABLE villages;--"} {
		find(text) // find requires 200
	}
	require.NotEmpty(t, find("%gedongtengen_"))

	// Without a word no search query runs: the role may not even read the regions.
	_, err := a.sessions.Owner.Exec(t.Context(), `REVOKE SELECT ON districts, villages FROM hris_app`)
	require.NoError(t, err)
	for _, text := range []string{"%%%", "___", "&|!", "'''", "   "} {
		require.Equal(t, []location.RegionDTO{}, find(text), text)
	}
}

// H02: q has 3 to 64 characters, and the right and the Company are checked.
func TestARefusedRegionSearch(t *testing.T) {
	a := newSearchApp(t, withoutSearch)
	ptA := a.sessions.NewCompany(t)
	for _, m := range []mode{companyMode, groupMode} {
		who := a.writer(t, m, ptA)
		for _, path := range []string{"/regions", regions("ab"), regions(strings.Repeat("a", 65))} {
			testkit.RequireError(t, a.get(t, m, ptA, who, path), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		}
		require.Equal(t, http.StatusOK, a.get(t, m, ptA, who, regions(strings.Repeat("a", 64))).Status)
		reader := m.signIn(t, a.sessions, ptA, m.read)
		require.Equal(t, http.StatusForbidden, a.get(t, m, ptA, reader, regions("gambir")).Status)
	}
}
