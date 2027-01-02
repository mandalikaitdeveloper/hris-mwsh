package location_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// uploadLimit is the largest request of an upload: 1 MB of file and 16 KB for the frame of the form (BR27).
const uploadLimit = 1<<20 + 16<<10

// upload sends a multipart request, which testkit cannot build, through the real router.
func upload(t *testing.T, handler http.Handler, path, token, companyID string, size int) testkit.Response {
	t.Helper()
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, err := writer.CreateFormFile("file", "lokasi.csv")
	require.NoError(t, err)
	_, err = part.Write(bytes.Repeat([]byte("a"), size))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, &form)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("X-Company-Id", companyID)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return testkit.Response{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
}

func newUploadHandler(t *testing.T, kit *testkit.DB) http.Handler {
	t.Helper()
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	wired, err := app.New(app.Deps{Pool: kit.App, Redis: cache, RateLimitKey: key})
	require.NoError(t, err)
	return wired.Handler
}

// Until the import is built, each operation answers 503 to a person who holds the key. The key is checked first, as
// TestEachOperationOpensWithItsKeyOnly shows.
func TestEachImportOperationIsNotBuiltYet(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA := kit.NewCompany(t)
		who := m.signIn(t, kit, ptA, m.imports)
		handler := newUploadHandler(t, kit.DB)

		for _, one := range importAccess(m) {
			if one.path == "/template" || one.path == "/columns" {
				continue
			}
			var res testkit.Response
			if one.method == http.MethodPost && one.path == "" {
				res = upload(t, handler, m.importBase, who.Token, ptA.String(), 10)
			} else {
				res = kit.Do(t, testkit.Request{
					Method: one.method, Path: m.importBase + one.path, Token: who.Token, CompanyID: ptA, Body: one.body,
				})
			}
			testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
		}
	})
}

// S06: the upload has its own body limit.
func TestAnUploadAboveItsLimitIsTooLarge(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA := kit.NewCompany(t)
		who := m.signIn(t, kit, ptA, m.imports)
		handler := newUploadHandler(t, kit.DB)

		testkit.RequireError(t, upload(t, handler, m.importBase, who.Token, ptA.String(), uploadLimit),
			http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
		testkit.RequireError(t, upload(t, handler, m.importBase, who.Token, ptA.String(), 1<<20),
			http.StatusServiceUnavailable, apierror.CodeUnavailable)
	})
}

// document is the part of openapi.json that the web app builds against.
type document struct {
	Paths      map[string]map[string]operation
	Components struct{ Schemas map[string]schema }
}

type operation struct {
	OperationID string `json:"operationId"`
	Permission  string `json:"x-permission"`
	RequestBody *struct {
		Required bool
		Content  map[string]struct{ Schema schema }
	}
	Responses map[string]struct {
		Content map[string]struct{ Schema schema }
	}
}

type schema struct {
	Ref        string `json:"$ref"`
	Type       any
	Format     string
	Enum       []string
	Required   []string
	Properties map[string]schema
	Items      *schema
	AnyOf      []schema
	MaxItems   int
	MaxLength  int
}

func contract(t *testing.T) document {
	t.Helper()
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	raw, err := json.Marshal(wired.API.OpenAPI())
	require.NoError(t, err)
	var out document
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

// docs/modules/location/api.md → Import: the six operations of each mode with their statuses.
func TestTheContractHoldsTheImportOfBothModes(t *testing.T) {
	doc := contract(t)
	for _, m := range []struct{ base, prefix, key string }{
		{"/hr/locations/imports", "location", "location:import"},
		{"/hr/group/locations/imports", "group-location", "location_setup:import"},
	} {
		for _, one := range []struct {
			method, path, id string
			success          int
			errors           []int
			answer, media    string
		}{
			{"get", "/template", "get-%s-import-template", 200, []int{401, 403}, "", "text/csv"},
			{"get", "/columns", "list-%s-import-columns", 200, []int{401, 403}, "LocationImportColumnList", "application/json"},
			{"post", "", "upload-%s-import", 201, []int{400, 401, 403, 409, 413, 422, 429, 503, 504}, "LocationImportDTO", "application/json"},
			{"get", "/{import_id}", "get-%s-import", 200, []int{401, 403, 404, 504}, "LocationImportDTO", "application/json"},
			{"post", "/{import_id}/start", "start-%s-import", 202, []int{400, 401, 403, 404, 409, 422, 504}, "LocationImportDTO", "application/json"},
			{"get", "/{import_id}/rows", "get-%s-import-rows", 200, []int{401, 403, 404, 504}, "", "text/csv"},
		} {
			op, ok := doc.Paths[m.base+one.path][one.method]
			require.True(t, ok, "%s %s", one.method, m.base+one.path)
			require.Equal(t, fmt.Sprintf(one.id, m.prefix), op.OperationID)
			require.Equal(t, m.key, op.Permission, op.OperationID)

			var statuses []int
			for status := range op.Responses {
				code, err := strconv.Atoi(status)
				require.NoError(t, err)
				statuses = append(statuses, code)
			}
			// Huma adds 422 to an operation with an input, and 500 to each one.
			want := append([]int{one.success, 500}, one.errors...)
			if one.path == "/{import_id}" || one.path == "/{import_id}/rows" {
				want = append(want, 422)
			}
			require.ElementsMatch(t, want, statuses, op.OperationID)

			answer, ok := op.Responses[strconv.Itoa(one.success)].Content[one.media]
			require.True(t, ok, "%s answers %s", op.OperationID, one.media)
			if one.answer != "" {
				require.Equal(t, "#/components/schemas/"+one.answer, answer.Schema.Ref, op.OperationID)
			}
		}

		sent := doc.Paths[m.base]["post"].RequestBody
		require.True(t, sent.Required)
		form := sent.Content["multipart/form-data"].Schema
		require.Equal(t, []string{"file"}, form.Required)
		require.Equal(t, "binary", form.Properties["file"].Format)

		start := doc.Paths[m.base+"/{import_id}/start"]["post"].RequestBody
		require.True(t, start.Required)
		require.Equal(t, "#/components/schemas/LocationImportStartInput", start.Content["application/json"].Schema.Ref)
	}
}

func TestTheAnswersOfAnImportHaveTheirFieldsAndEnums(t *testing.T) {
	schemas := contract(t).Components.Schemas
	required := func(name string, fields ...string) map[string]schema {
		found := schemas[name]
		got := slices.Clone(found.Required)
		slices.Sort(got)
		slices.Sort(fields)
		require.Equal(t, fields, got, name)
		for _, field := range fields {
			require.Contains(t, found.Properties, field, name)
		}
		return found.Properties
	}
	nullable := []any{"string", "null"}

	column := required("LocationImportColumnDTO", "name", "required", "example", "help")
	require.Equal(t, "string", column["name"].Type)
	required("LocationImportColumnList", "items")

	run := required("LocationImportDTO", "id", "status", "companies", "rejected_rows", "wrong", "wrong_on_update", "ignored_columns")
	require.Equal(t, []string{"previewed", "running", "done"}, run["status"].Enum)
	require.Equal(t, "array", run["companies"].Type, "never null")
	require.Equal(t, "array", run["rejected_rows"].Type, "never null")
	require.Equal(t, "array", run["ignored_columns"].Type, "never null")
	require.Equal(t, 20, run["ignored_columns"].MaxItems)
	require.Equal(t, 60, run["ignored_columns"].Items.MaxLength)

	company := required("LocationImportCompanyDTO", "id", "code", "name", "status", "failure",
		"new", "existing", "wrong", "wrong_on_update", "added", "updated", "unchanged", "skipped")
	require.Equal(t, []string{"previewed", "pending", "running", "done", "failed"}, company["status"].Enum)
	require.Len(t, company["failure"].AnyOf, 2)
	require.Equal(t, []string{"rows_changed", "right_lost", "stopped", "busy"}, company["failure"].AnyOf[0].Enum)
	require.Equal(t, "null", company["failure"].AnyOf[1].Type)

	row := required("LocationImportRowDTO", "line", "company_code", "column", "message", "update_only")
	require.Equal(t, nullable, row["company_code"].Type)
	require.Equal(t, nullable, row["column"].Type)
	require.Equal(t, "boolean", row["update_only"].Type)

	start := required("LocationImportStartInput", "existing")
	require.Equal(t, []string{"skip", "update"}, start["existing"].Enum)
}
