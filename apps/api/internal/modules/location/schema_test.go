package location_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
)

// A Location without a point answers null, so the contract says that the field can be null.
func TestThePointOfAnAnswerCanBeNullInTheContract(t *testing.T) {
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	raw, err := json.Marshal(wired.API.OpenAPI().Components.Schemas.Map()["LocationDTO"].Properties["point"])
	require.NoError(t, err)

	require.JSONEq(t, `{"anyOf":[{"$ref":"#/components/schemas/LocationPoint"},{"type":"null"}],
		"description":"Null without a point"}`, string(raw))
}

// The API accepts null for each optional field of an input, so the contract says it too (H02). The limits stay.
func TestTheOptionalFieldsOfAnInputCanBeNullInTheContract(t *testing.T) {
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	schemas := wired.API.OpenAPI().Components.Schemas.Map()
	asMap := func(value any) map[string]any {
		raw, err := json.Marshal(value)
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal(raw, &out))
		return out
	}
	// The point of an input is the schema of LocationPoint itself, which also takes null. Its own schema does not.
	point := asMap(schemas["LocationPoint"])
	require.Equal(t, "object", point["type"])
	point["type"] = []any{"object", "null"}
	point["description"] = "null or missing means no point"

	for _, input := range []string{"LocationInput", "LocationChange"} {
		field := func(name string) map[string]any { return asMap(schemas[input].Properties[name]) }
		require.Equal(t, point, field("point"), input)
		require.Equal(t, map[string]any{
			"type": []any{"string", "null"}, "maxLength": 13.0, "description": "null or missing means no village",
		}, field("village_code"), input)
		require.Equal(t, map[string]any{
			"type": []any{"string", "null"}, "pattern": "^[0-9]{5}$",
			"description": "null or missing means the code of the village",
		}, field("postal_code"), input)
		require.Equal(t, map[string]any{
			"type": []any{"string", "null"}, "maxLength": 30.0, "description": "An empty text or null means no phone",
		}, field("phone"), input)
		require.Equal(t, map[string]any{
			"type": []any{"string", "null"}, "enum": []any{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"},
			"description": "null or missing means the zone of the province",
		}, field("time_zone"), input)
		for _, name := range []string{"village_code", "postal_code", "phone", "point", "time_zone"} {
			require.NotContains(t, schemas[input].Required, name, input)
		}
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
