package apierror_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
)

type input struct {
	Body struct {
		Name   string `json:"name" minLength:"3"`
		Active bool   `json:"active,omitempty"`
	}
}

// api answers POST /items with the error of the handler.
func api(t *testing.T, fail error) humatest.TestAPI {
	t.Helper()
	apierror.Install()
	config := huma.DefaultConfig("test", "1")
	config.Transformers = append(config.Transformers, apierror.AddRequestID)
	_, testAPI := humatest.New(t, config)
	huma.Register(testAPI, huma.Operation{OperationID: "add", Method: http.MethodPost, Path: "/items"},
		func(context.Context, *input) (*struct{}, error) { return nil, fail })
	return testAPI
}

func errorBody(t *testing.T, res *httptest.ResponseRecorder) apierror.ErrorBody {
	t.Helper()
	var body apierror.ErrorBody
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &body))
	return body
}

func TestABusinessErrorIsWrittenWithTheRequestID(t *testing.T) {
	testAPI := api(t, apierror.Conflict("name", "Nama ini sudah dipakai."))
	ctx := apierror.WithRequestID(t.Context(), "request-1234")

	res := testAPI.PostCtx(ctx, "/items", map[string]any{"name": "Contoh"})

	require.Equal(t, http.StatusConflict, res.Code)
	body := errorBody(t, res)
	require.Equal(t, apierror.CodeConflict, body.Code)
	require.Equal(t, "request-1234", body.RequestID)
	require.Equal(t, []apierror.Detail{{Path: "name", Code: "taken", Message: "Nama ini sudah dipakai."}}, body.Details)
}

func TestAnUnknownErrorSendsNoInternalText(t *testing.T) {
	testAPI := api(t, errors.New("pq: relation secret_table does not exist"))

	res := testAPI.Post("/items", map[string]any{"name": "Contoh"})

	require.Equal(t, http.StatusInternalServerError, res.Code)
	require.Equal(t, apierror.CodeInternal, errorBody(t, res).Code)
	require.NotContains(t, res.Body.String(), "secret_table")
}

func TestAWrongFieldNamesThePathAndNeverTheValue(t *testing.T) {
	testAPI := api(t, nil)
	for name, c := range map[string]struct {
		body map[string]any
		want apierror.Detail
	}{
		"missing":    {map[string]any{}, apierror.Detail{Path: "name", Code: "required", Message: "wajib diisi"}},
		"too short":  {map[string]any{"name": "zq"}, apierror.Detail{Path: "name", Code: "invalid", Message: "minimal 3 karakter"}},
		"unknown":    {map[string]any{"name": "Contoh", "zq": 1}, apierror.Detail{Path: "zq", Code: "unknown_field", Message: "kolom tidak dikenal"}},
		"wrong type": {map[string]any{"name": "Contoh", "active": "zq"}, apierror.Detail{Path: "active", Code: "invalid", Message: "harus berupa ya atau tidak"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := testAPI.Post("/items", c.body)

			require.Equal(t, http.StatusUnprocessableEntity, res.Code)
			require.Equal(t, []apierror.Detail{c.want}, errorBody(t, res).Details)
			require.NotContains(t, res.Body.String(), `"value"`)
		})
	}
}

func TestMalformedJSONIsNotQuotedBack(t *testing.T) {
	res := api(t, nil).Post("/items", "Content-Type: application/json", strings.NewReader(`{"name": zqzq`))

	require.Equal(t, http.StatusBadRequest, res.Code)
	require.Equal(t, apierror.CodeBadRequest, errorBody(t, res).Code)
	require.NotContains(t, res.Body.String(), "zqzq")
}

func TestFromMapsOnlyTheSharedTechnicalErrors(t *testing.T) {
	for _, err := range []error{context.DeadlineExceeded, &pgconn.PgError{Code: "57014"}, &pgconn.PgError{Code: "55P03"}} {
		body, ok := errors.AsType[*apierror.ErrorBody](apierror.From(err))
		require.True(t, ok, err)
		require.Equal(t, http.StatusGatewayTimeout, body.GetStatus())
	}
	// The text of PostgreSQL can hold a part of the value, so the answer has a fixed text (S03).
	refused, ok := errors.AsType[*apierror.ErrorBody](apierror.From(
		fmt.Errorf("insert division: %w", &pgconn.PgError{Code: "22021", Message: `invalid byte sequence for encoding "UTF8": 0x00`})))
	require.True(t, ok)
	require.Equal(t, http.StatusUnprocessableEntity, refused.GetStatus())
	require.Equal(t, apierror.ValidationFailed(), refused)
	other := &pgconn.PgError{Code: "23505"}
	require.Same(t, other, apierror.From(other))
}

// The contract lists every code, so a new constant that is not in the enum is a contract defect (H05).
func TestTheSchemaListsEveryErrorCode(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "codes.go", nil, 0)
	require.NoError(t, err)
	var declared []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || !strings.HasPrefix(spec.Names[0].Name, "Code") {
			return true
		}
		literal, ok := spec.Values[0].(*ast.BasicLit)
		require.True(t, ok)
		value, err := strconv.Unquote(literal.Value)
		require.NoError(t, err)
		declared = append(declared, value)
		return true
	})
	var listed []string
	for _, value := range apierror.Code("").Schema(nil).Enum {
		code, ok := value.(apierror.Code)
		require.True(t, ok)
		listed = append(listed, string(code))
	}
	require.ElementsMatch(t, declared, listed)
	require.Contains(t, listed, "invalid_credentials")
}

// The codes of a CSV import are part of the closed enums of the contract (docs/modules/location/api.md → Import).
func TestTheContractListsTheCodesOfAnImport(t *testing.T) {
	registry := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)

	require.Contains(t, apierror.Code("").Schema(registry).Enum, apierror.Code("import_has_errors"))

	detail := huma.SchemaFromType(registry, reflect.TypeFor[apierror.Detail]())
	for _, code := range []string{"file_type", "file_broken", "column_missing", "column_foreign", "column_repeated", "too_many_rows", "no_rows"} {
		require.Contains(t, detail.Properties["code"].Enum, code)
	}
}
