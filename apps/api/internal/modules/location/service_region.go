package location

import (
	"slices"
	"strings"
	"unicode"

	"hris/api/internal/modules/location/internal/store"
)

// The rule of the region of a point (api.md → Request rules, BR30): the names of the answer of the address service
// must name one regency, one district in it, and one village in that district.

// leadWords lists the words that only name the level, before a name. The longer ones come first.
func leadWords() []string {
	return []string{
		"kota administrasi", "kabupaten administrasi", "kota adm", "kabupaten adm", "kab adm",
		"kota", "kabupaten", "kab", "kecamatan", "kec", "kelurahan", "kel", "desa", "ds",
		"distrik", "kapanewon", "kemantren", "kalurahan", "nagari", "gampong",
	}
}

// regionKey is the form of a name that is compared: without capitals, signs, and a leading word of a level.
func regionKey(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for _, lead := range leadWords() {
		parts := strings.Fields(lead)
		if len(words) > len(parts) && slices.Equal(words[:len(parts)], parts) {
			words = words[len(parts):]
			break
		}
	}
	return strings.Join(words, "")
}

// regionKeys returns what FindRegionsByNames looks for: the key of each name, alone and after each leading word,
// because a name of the tables can start with one.
func regionKeys(names []string) []string {
	var keys []string
	for _, name := range names {
		key := regionKey(name)
		if key == "" || slices.Contains(keys, key) {
			continue
		}
		keys = append(keys, key)
		for _, lead := range leadWords() {
			keys = append(keys, strings.ReplaceAll(lead, " ", "")+key)
		}
	}
	return keys
}

// chooseRegion returns the village that the names give, else the district, else nil. A row is a district, with one of
// its villages or without one. The postal code is the one of the own village, never the one of the service.
func chooseRegion(names []string, rows []store.FindRegionsByNamesRow) *RegionDTO {
	named := make(map[string]bool, len(names))
	for _, name := range names {
		if key := regionKey(name); key != "" {
			named[key] = true
		}
	}
	var districts, villages []store.FindRegionsByNamesRow
	for _, row := range rows {
		if !named[regionKey(row.RegencyName)] || !named[regionKey(row.DistrictName)] {
			continue
		}
		sameDistrict := func(other store.FindRegionsByNamesRow) bool { return other.DistrictCode == row.DistrictCode }
		if !slices.ContainsFunc(districts, sameDistrict) {
			districts = append(districts, row)
		}
		if row.VillageName != nil && named[regionKey(*row.VillageName)] {
			villages = append(villages, row)
		}
	}
	district, ok := clearOne(districts, func(row store.FindRegionsByNamesRow) bool {
		return regionKey(row.DistrictName) == regionKey(row.RegencyName)
	})
	if !ok {
		return nil
	}
	villages = slices.DeleteFunc(villages, func(row store.FindRegionsByNamesRow) bool {
		return row.DistrictCode != district.DistrictCode
	})
	found, ok := clearOne(villages, func(row store.FindRegionsByNamesRow) bool {
		return regionKey(*row.VillageName) == regionKey(row.DistrictName)
	})
	if !ok {
		found = district
		found.VillageCode, found.VillageName, found.PostalCode = nil, nil, nil
	}
	region := RegionDTO(found)
	return &region
}

// clearOne returns the only candidate. One with the name of the level above counts only when no other one fits.
func clearOne(
	rows []store.FindRegionsByNamesRow, likeAbove func(store.FindRegionsByNamesRow) bool,
) (store.FindRegionsByNamesRow, bool) {
	others := slices.DeleteFunc(slices.Clone(rows), likeAbove)
	if len(others) == 0 {
		others = rows
	}
	if len(others) != 1 {
		return store.FindRegionsByNamesRow{}, false
	}
	return others[0], true
}
