package geocode

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxName is longer than any name of a region with its leading word.
const maxName = 150

// Address is what the service says about a point. Each text is foreign data (S23).
type Address struct {
	Street string   // the street and the house number, or "" without a usable one
	Names  []string // names of levels; the field of a name says nothing about its level
}

// Reverse returns the address of a point, or an empty one when the service finds nothing. The service gets the
// coordinates with 5 decimals, about 1 m. It shares the cache, the limit, and the errors of Search.
func (c *Client) Reverse(ctx context.Context, latitude, longitude float64) (Address, error) {
	lat, lon := strconv.FormatFloat(latitude, 'f', 5, 64), strconv.FormatFloat(longitude, 'f', 5, 64)
	params := url.Values{
		"format": {"jsonv2"}, "lat": {lat}, "lon": {lon}, "zoom": {"18"}, "addressdetails": {"1"},
		"layer": {"address"}, "accept-language": {"id"},
	}
	found, err := c.ask(ctx, "reverse", "point "+lat+" "+lon, params, func(body []byte) (answer, error) {
		address, err := decodeAddress(body)
		return answer{address: address}, err
	})
	return found.address, err
}

// decodeAddress reads the typed fields of an answer (C04, S23). Nothing found is an answer with the field error.
func decodeAddress(body []byte) (Address, error) {
	var result struct {
		Error   string `json:"error"`
		Address *struct {
			Road          string `json:"road"`
			HouseNumber   string `json:"house_number"`
			Neighbourhood string `json:"neighbourhood"`
			Suburb        string `json:"suburb"`
			Village       string `json:"village"`
			Town          string `json:"town"`
			Municipality  string `json:"municipality"`
			CityDistrict  string `json:"city_district"`
			District      string `json:"district"`
			County        string `json:"county"`
			City          string `json:"city"`
			Regency       string `json:"regency"`
		} `json:"address"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Error == "" && result.Address == nil {
		return Address{}, reason("answer not readable")
	}
	var out Address
	found := result.Address
	if found == nil {
		return out, nil
	}
	if road := strings.TrimSpace(found.Road); road != "" {
		if street := strings.TrimSpace(road + " " + strings.TrimSpace(found.HouseNumber)); usableLabel(street) {
			out.Street = street
		}
	}
	for _, name := range []string{
		found.Neighbourhood, found.Suburb, found.Village, found.Town, found.Municipality, found.CityDistrict,
		found.District, found.County, found.City, found.Regency,
	} {
		if strings.TrimSpace(name) != "" && utf8.RuneCountInString(name) <= maxName &&
			!strings.ContainsFunc(name, unicode.IsControl) {
			out.Names = append(out.Names, name)
		}
	}
	return out, nil
}
