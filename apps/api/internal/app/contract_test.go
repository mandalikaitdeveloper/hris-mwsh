package app_test

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

func newApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(app.Deps{})
	require.NoError(t, err)
	return a
}

// An operation without a declared access is closed at run time (S01). This test finds it earlier (H08).
func TestEveryOperationDeclaresItsAccess(t *testing.T) {
	require.Empty(t, contractFaults(newApp(t).API.OpenAPI()))
}

// The app has no operation yet, so the check above proves nothing alone. These operations show that it finds each fault.
func TestTheContractCheckFindsEachFault(t *testing.T) {
	key := func(k permission.Key) map[string]any { return map[string]any{actor.KeyExtension: k} }
	oneOf := func(keys ...permission.Key) map[string]any { return map[string]any{actor.KeyExtension: keys} }
	access := func(v string) map[string]any { return map[string]any{actor.KeyExtension: v} }
	multipart := &huma.RequestBody{Content: map[string]*huma.MediaType{"multipart/form-data": {}}}

	for _, test := range []struct {
		name, path string
		op         huma.Operation
		faulty     bool
	}{
		{"company key", "/hr/things", huma.Operation{Extensions: key(permission.AccountAccess)}, false},
		{"group key", "/hr/group/things", huma.Operation{Extensions: key(permission.AccountSetupAccess)}, false},
		{"one of two company keys", "/hr/things", huma.Operation{
			Extensions: oneOf(permission.AccountRead, permission.AccountWrite),
		}, false},
		{"one of two group keys", "/hr/group/things", huma.Operation{
			Extensions: oneOf(permission.AccountSetupRead, permission.AccountSetupWrite),
		}, false},
		{"reference", "/hr/things/options", huma.Operation{
			Extensions: map[string]any{actor.ReferenceExtension: permission.Reference("thing.options")},
		}, false},
		{"own rows", "/me/things", huma.Operation{Extensions: access("session")}, false},
		{"own account", "/hr/session", huma.Operation{Extensions: access("session")}, false},
		{"own account below", "/hr/account/password", huma.Operation{Extensions: access("session")}, false},
		{"own session handoff", "/hr/session/handoff", huma.Operation{Extensions: access("session")}, false},
		{"public", "/auth/things", huma.Operation{Extensions: access("public")}, false},

		{"hr without access", "/hr/things", huma.Operation{}, true},
		{"hr with a session only", "/hr/accounts/{id}/access", huma.Operation{Extensions: access("session")}, true},
		{"hr with a key and a reference", "/hr/things", huma.Operation{Extensions: map[string]any{
			actor.KeyExtension: permission.AccountAccess, actor.ReferenceExtension: permission.Reference("thing.options"),
		}}, true},
		{"unknown key", "/hr/things", huma.Operation{Extensions: key("thing:read")}, true},
		{"group key in a company path", "/hr/things", huma.Operation{Extensions: key(permission.AccountSetupAccess)}, true},
		{"company key in a group path", "/hr/group/things", huma.Operation{Extensions: key(permission.AccountAccess)}, true},
		{"empty list", "/hr/things", huma.Operation{Extensions: oneOf()}, true},
		{"list of one key", "/hr/things", huma.Operation{Extensions: oneOf(permission.AccountRead)}, true},
		{"list with one key twice", "/hr/things", huma.Operation{
			Extensions: oneOf(permission.AccountRead, permission.AccountRead),
		}, true},
		{"list with an unknown key", "/hr/things", huma.Operation{Extensions: oneOf(permission.AccountRead, "thing:read")}, true},
		{"list with a group key in a company path", "/hr/things", huma.Operation{
			Extensions: oneOf(permission.AccountRead, permission.AccountSetupRead),
		}, true},
		{"list and a reference", "/hr/things", huma.Operation{Extensions: map[string]any{
			actor.KeyExtension:       []permission.Key{permission.AccountRead, permission.AccountWrite},
			actor.ReferenceExtension: permission.Reference("thing.options"),
		}}, true},
		{"list of one key and a reference", "/hr/things", huma.Operation{Extensions: map[string]any{
			actor.KeyExtension:       []permission.Key{permission.AccountRead},
			actor.ReferenceExtension: permission.Reference("thing.options"),
		}}, true},
		{"list of texts", "/hr/things", huma.Operation{Extensions: map[string]any{
			actor.KeyExtension: []string{"account:read", "account:write"},
		}}, true},
		{"own account with a list", "/hr/account/password", huma.Operation{
			Extensions: oneOf(permission.AccountRead, permission.AccountWrite),
		}, true},
		{"own rows with a list", "/me/things", huma.Operation{
			Extensions: oneOf(permission.AccountRead, permission.AccountWrite),
		}, true},
		{"own account with a key", "/hr/account/password", huma.Operation{Extensions: key(permission.AccountAccess)}, true},
		{"own rows without session", "/me/things", huma.Operation{Extensions: access("public")}, true},
		{"public without a declaration", "/auth/things", huma.Operation{}, true},
		{"upload without a limit", "/auth/things", huma.Operation{Extensions: access("public"), RequestBody: multipart}, true},
		{"upload with a limit", "/auth/things", huma.Operation{
			Extensions: access("public"), RequestBody: multipart, MaxBodyBytes: 1,
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			op := test.op
			faults := contractFaults(&huma.OpenAPI{Paths: map[string]*huma.PathItem{test.path: {Post: &op}}})
			if test.faulty {
				require.NotEmpty(t, faults)
				return
			}
			require.Empty(t, faults)
		})
	}
}

// ownAccountPath reports the paths of the route group for the own Account (ADR 0022). "/hr/accounts/…" is not one.
func ownAccountPath(path string) bool {
	return path == "/hr/session" || strings.HasPrefix(path, "/hr/session/") || strings.HasPrefix(path, "/hr/account/")
}

func contractFaults(document *huma.OpenAPI) []string {
	var faults []string
	for path, item := range document.Paths {
		for method, op := range map[string]*huma.Operation{
			"GET": item.Get, "POST": item.Post, "PUT": item.Put, "PATCH": item.Patch, "DELETE": item.Delete,
		} {
			if op == nil {
				continue
			}
			if fault := accessFault(path, op); fault != "" {
				faults = append(faults, method+" "+path+": "+fault)
			}
			if op.RequestBody != nil && op.RequestBody.Content["multipart/form-data"] != nil && op.MaxBodyBytes <= 0 {
				faults = append(faults, method+" "+path+": an upload without a limit (S06)")
			}
		}
	}
	return faults
}

func accessFault(path string, op *huma.Operation) string {
	access := op.Extensions[actor.KeyExtension]
	switch {
	case ownAccountPath(path), strings.HasPrefix(path, "/me/"):
		if access != "session" {
			return `needs the access "session"`
		}
	case strings.HasPrefix(path, "/hr/"):
		return hrFault(path, op)
	default:
		if access != "public" {
			return `needs the access "public"`
		}
	}
	return ""
}

func hrFault(path string, op *huma.Operation) string {
	_, hasKey := op.Extensions[actor.KeyExtension]
	_, isReference := op.Extensions[actor.ReferenceExtension].(permission.Reference)
	if hasKey == isReference {
		return "needs one key, a list of keys, or one reference"
	}
	if !hasKey {
		return ""
	}
	keys := declaredKeys(op)
	if len(keys) == 0 {
		return "needs a constant of the registry, or a list of two or more"
	}
	want := permission.Company
	if strings.HasPrefix(path, "/hr/group/") {
		want = permission.Group
	}
	for i, key := range keys {
		def, known := permission.Lookup(key)
		switch {
		case !known:
			return "names an unknown key"
		case def.Scope != want:
			return "names a key of the other scope"
		case slices.Contains(keys[:i], key):
			return "names a key twice"
		}
	}
	return ""
}

// declaredKeys reads one key, or a list when one of several keys is enough. It returns nil for anything else, also for a
// list of one key: one key is no list.
func declaredKeys(op *huma.Operation) []permission.Key {
	switch access := op.Extensions[actor.KeyExtension].(type) {
	case permission.Key:
		return []permission.Key{access}
	case []permission.Key:
		if len(access) > 1 {
			return access
		}
	}
	return nil
}

// A null object is not valid OpenAPI, and cmd/openapi writes the document also for a part that stays empty. The
// text "null" as a type of a nullable field is valid, so the test looks for the value.
func TestTheDocumentHoldsNoNullValue(t *testing.T) {
	raw, err := json.Marshal(newApp(t).API.OpenAPI())
	require.NoError(t, err)
	var document any
	require.NoError(t, json.Unmarshal(raw, &document))

	require.Empty(t, nullValues("document", document))
}

func nullValues(path string, value any) []string {
	var found []string
	switch typed := value.(type) {
	case nil:
		found = append(found, path)
	case map[string]any:
		for key, child := range typed {
			found = append(found, nullValues(path+"."+key, child)...)
		}
	case []any:
		for i, child := range typed {
			found = append(found, nullValues(path+"."+strconv.Itoa(i), child)...)
		}
	}
	return found
}

// The web apps have one text per code. A code that the document misses reaches the user without a text (H05).
func TestContractListsEveryErrorCode(t *testing.T) {
	a := newApp(t)
	// The document holds the error body only when an operation names it.
	huma.Get(a.API, "/probe", func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	raw, err := json.Marshal(a.API.OpenAPI())
	require.NoError(t, err)
	var document struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct{ Enum []string }
			}
		}
	}
	require.NoError(t, json.Unmarshal(raw, &document))

	require.ElementsMatch(t, declaredCodes(t), document.Components.Schemas["ErrorBody"].Properties["code"].Enum)
}

// declaredCodes reads the constants, so a constant that is missing in the list of the enum fails the test.
func declaredCodes(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "../platform/apierror/codes.go", nil, 0)
	require.NoError(t, err)
	var found []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || !strings.HasPrefix(spec.Names[0].Name, "Code") {
			return true
		}
		literal, ok := spec.Values[0].(*ast.BasicLit)
		require.True(t, ok, spec.Names[0].Name)
		value, err := strconv.Unquote(literal.Value)
		require.NoError(t, err)
		found = append(found, value)
		return true
	})
	return found
}

// The client build makes one type per schema name, so two DTOs with one name must stop the start (H04).
func TestTwoDTOsWithOneNameStopTheStart(t *testing.T) {
	a := newApp(t)

	registerFirstTwin(a.API)

	require.Panics(t, func() { registerSecondTwin(a.API) })
}

// Each function declares its own type "twin", as two modules would declare their DTOs.
func registerFirstTwin(api huma.API) {
	type twin struct{ Name string }
	huma.Get(api, "/first", func(context.Context, *struct{}) (*struct{ Body twin }, error) { return nil, nil })
}

func registerSecondTwin(api huma.API) {
	type twin struct{ Number int }
	huma.Get(api, "/second", func(context.Context, *struct{}) (*struct{ Body twin }, error) { return nil, nil })
}
