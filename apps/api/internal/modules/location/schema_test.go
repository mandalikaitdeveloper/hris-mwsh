package location_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
)

// A Location without a point answers null, so the contract says that the field can be null. The input does not change.
func TestOnlyThePointOfAnAnswerCanBeNullInTheContract(t *testing.T) {
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	schemas := wired.API.OpenAPI().Components.Schemas.Map()
	point := func(name string) string {
		raw, err := json.Marshal(schemas[name].Properties["point"])
		require.NoError(t, err)
		return string(raw)
	}

	require.JSONEq(t, `{"anyOf":[{"$ref":"#/components/schemas/LocationPoint"},{"type":"null"}],
		"description":"Null without a point"}`, point("LocationDTO"))
	for _, input := range []string{"LocationInput", "LocationChange"} {
		require.NotContains(t, point(input), "anyOf", input)
		require.Contains(t, point(input), `"$ref":"#/components/schemas/LocationPoint"`, input)
	}
}

// The village and the postal code are optional, so an answer can hold null (BR17, BR18).
func TestTheOptionalRegionFieldsOfAnAnswerCanBeNullInTheContract(t *testing.T) {
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	schemas := wired.API.OpenAPI().Components.Schemas.Map()
	for _, name := range []string{"LocationDTO", "RegionDTO"} {
		for _, field := range []string{"village_code", "village_name", "postal_code"} {
			raw, err := json.Marshal(schemas[name].Properties[field])
			require.NoError(t, err)
			require.Contains(t, string(raw), `["string","null"]`, "%s.%s", name, field)
		}
	}
}
