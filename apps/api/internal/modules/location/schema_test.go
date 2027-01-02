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
