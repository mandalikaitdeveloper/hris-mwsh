package location

import (
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location/internal/store"
)

// candidate is one row of the query: a district, and a village of it when village is not empty.
func candidate(regency, districtCode, district, villageCode, village string) store.FindRegionsByNamesRow {
	row := store.FindRegionsByNamesRow{RegencyName: regency, DistrictCode: districtCode, DistrictName: district}
	if village != "" {
		postal := "12345"
		row.VillageCode, row.VillageName, row.PostalCode = &villageCode, &village, &postal
	}
	return row
}

// N20, BR30: the names of an answer must name one regency, one district in it, and one village in that district.
func TestTheNamesOfAnAnswerChooseOneRegion(t *testing.T) {
	genteng := []store.FindRegionsByNamesRow{
		candidate("Kota Surabaya", "35.78.07", "Genteng", "35.78.07.1002", "Genteng"),
		candidate("Kota Surabaya", "35.78.07", "Genteng", "35.78.07.1004", "Ketabang"),
	}
	mataram := []store.FindRegionsByNamesRow{
		candidate("Kota Mataram", "52.71.02", "Mataram", "52.71.02.1011", "Pejanggik"),
		candidate("Kota Mataram", "52.71.05", "Selaparang", "", ""),
	}
	for name, one := range map[string]struct {
		names             []string
		rows              []store.FindRegionsByNamesRow
		district, village string
	}{
		"a clear village": {
			[]string{"Suryatmajan", "Danurejan", "Kota Yogyakarta"},
			[]store.FindRegionsByNamesRow{candidate("Kota Yogyakarta", "34.71.04", "Danurejan", "34.71.04.1001", "Suryatmajan")},
			"34.71.04", "34.71.04.1001",
		},
		"a village and its district have one name: the other village": {
			[]string{"Ketabang", "Genteng", "Surabaya"}, genteng, "35.78.07", "35.78.07.1004",
		},
		"only the name of the district: its village of that name": {
			[]string{"Genteng", "Surabaya"}, genteng, "35.78.07", "35.78.07.1002",
		},
		"a district with the name of its regency counts last": {
			[]string{"Pejanggik", "Pajang", "Selaparang", "Mataram"}, mataram, "52.71.05", "",
		},
		"only that district": {[]string{"Pejanggik", "Mataram"}, mataram, "52.71.02", "52.71.02.1011"},
		"a village that holds the name of its district": {
			[]string{"Kebayoran Lama Selatan", "Kebayoran Lama", "Jakarta Selatan"},
			[]store.FindRegionsByNamesRow{candidate("Kota Administrasi Jakarta Selatan", "31.74.05", "Kebayoran Lama",
				"31.74.05.1006", "Kebayoran Lama Selatan")},
			"31.74.05", "31.74.05.1006",
		},
		"leading words, capitals, and signs do not count": {
			[]string{"KEL. PEJANGGIK", "Kec. Mataram", "Kota  Mataram"}, mataram, "52.71.02", "52.71.02.1011",
		},
		"the district without a clear village": {
			[]string{"Genteng", "Kabupaten Surabaya", "Ketabang", "Embong Kaliasin"},
			append([]store.FindRegionsByNamesRow{
				candidate("Kota Surabaya", "35.78.07", "Genteng", "35.78.07.1005", "Embong Kaliasin"),
			}, genteng...),
			"35.78.07", "",
		},
		"one district in two regencies of one name": {
			[]string{"Babakan", "Bogor Tengah", "Bogor"},
			[]store.FindRegionsByNamesRow{
				candidate("Kota Bogor", "32.71.03", "Bogor Tengah", "32.71.03.1005", "Babakan"),
				candidate("Kabupaten Bogor", "32.01.01", "Cibinong", "", ""),
			},
			"32.71.03", "32.71.03.1005",
		},
		"two districts": {
			[]string{"Selaparang", "Ampenan", "Mataram"},
			append([]store.FindRegionsByNamesRow{candidate("Kota Mataram", "52.71.01", "Ampenan", "", "")}, mataram...),
			"", "",
		},
		"no district of the names": {[]string{"Imbi", "Ardipura", "Jayapura"}, nil, "", ""},
		// The query can return more than the names: this function compares whole names.
		"a district whose name only looks alike": {
			[]string{"Gede", "Yogyakarta"},
			[]store.FindRegionsByNamesRow{candidate("Kota Yogyakarta", "34.71.14", "Kotagede", "", "")}, "", "",
		},
		"a district of a regency that is not named": {
			[]string{"Danurejan"},
			[]store.FindRegionsByNamesRow{candidate("Kota Yogyakarta", "34.71.04", "Danurejan", "", "")}, "", "",
		},
		"no name": {nil, mataram, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			region := chooseRegion(one.names, one.rows)

			if one.district == "" {
				require.Nil(t, region)
				return
			}
			require.NotNil(t, region)
			require.Equal(t, one.district, region.DistrictCode)
			if one.village == "" {
				require.Nil(t, region.VillageCode)
				require.Nil(t, region.VillageName)
				require.Nil(t, region.PostalCode, "a district has no postal code")
				return
			}
			require.NotNil(t, region.VillageCode)
			require.Equal(t, one.village, *region.VillageCode)
			require.NotNil(t, region.PostalCode)
		})
	}
}

// The query finds a name with each leading word, so the words of the query and of the comparison are the same.
func TestTheNamesForTheQueryHoldEachLeadingWord(t *testing.T) {
	keys := regionKeys([]string{"Kel. Pejanggik", "Kota Administrasi Jakarta Pusat", "Pejanggik", "--"})

	for _, want := range []string{
		"pejanggik", "kelpejanggik", "gampongpejanggik", "jakartapusat", "kotaadministrasijakartapusat",
		"kabupatenjakartapusat",
	} {
		require.Contains(t, keys, want)
	}
	require.NotContains(t, keys, "")
	require.NotContains(t, keys, "kota", "a name without a letter gives no key")
	require.Len(t, keys, 2*(len(leadWords())+1), "each name once")
}
