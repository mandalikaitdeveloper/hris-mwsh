package location

import (
	"errors"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// formError is one refusal of the rules of the form, by the path of the field in the body.
type formError struct{ field, message string }

// formRules applies the rules that a body of the form passes: the schema of LocationInput and its Resolve. value holds
// the fields that a row of a file has, and input the same texts. So a file and the form have one set of rules.
func formRules(value map[string]any, input LocationInput) []formError {
	// The registry is made for each call: Huma keeps no state for a check, and the texts come after apierror.Install.
	registry := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	schema := registry.Schema(reflect.TypeFor[LocationInput](), false, "LocationInput")
	result := &huma.ValidateResult{}
	huma.Validate(registry, schema, huma.NewPathBuffer([]byte{}, 0), huma.ModeWriteToServer, value, result)
	// input is a copy, so Resolve trims and empties its own texts only.
	found := result.Errors
	found = append(found, input.Resolve(nil, huma.NewPathBuffer([]byte{}, 0))...)

	var out []formError
	for _, err := range found {
		if detail, ok := errors.AsType[*huma.ErrorDetail](err); ok {
			out = append(out, formError{field: detail.Location, message: detail.Message})
		}
	}
	return out
}
