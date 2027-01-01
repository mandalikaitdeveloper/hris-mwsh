# `internal/app`: Wiring, Config, Contract

`internal/app` is the composition root: the only package that knows every module (A06). It holds no business rule. The code is planned;
it was compiled and tested on 2026-12-30.

## Add a module

1. `<feature>.New(…)` in `New`, after the modules that it calls. The order shows the dependencies (A03).
2. `<feature>.Register(routes, svc)`. Register an operation only with a working handler and its test (flow §6.2).
3. `<feature>.AddWorkers(workers, svc)` in `jobs.go`, when it has jobs.
4. A new environment variable goes into `Config` and `.env.example` in one commit. A variable of the tests also goes into `.github/workflows/ci.yml`.

## `app.go`

```go
// Package app wires the platform and every module. It is the only package that knows all modules (A06).
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"hris/api/internal/modules/balance"
	"hris/api/internal/modules/division"
	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/jobs"
)

// Deps is what the outside gives to the app. A test passes fakes for external systems only (T04).
type Deps struct {
	Pool         *pgxpool.Pool
	Redis        *redis.Client
	Authenticate actor.Authenticator
	Notifier     employee.Notifier
}

// App holds the wired services.
type App struct {
	Handler http.Handler
	API     huma.API
	Probe   *httpserver.Probe

	divisions *division.Service
	employees *employee.Service
}

// New builds the services in the order of their dependencies.
func New(deps Deps) (*App, error) {
	apierror.Install()
	queue, err := jobs.NewInserter(deps.Pool)
	if err != nil {
		return nil, err
	}
	divisions := division.New(deps.Pool)
	employees := employee.New(deps.Pool, queue, divisions, deps.Notifier)
	balances := balance.New(deps.Pool)

	mux := http.NewServeMux()
	probe := httpserver.AddHealth(mux, map[string]httpserver.Check{
		"postgres": func(ctx context.Context) error { return deps.Pool.Ping(ctx) },
		"redis":    func(ctx context.Context) error { return deps.Redis.Ping(ctx).Err() },
	})
	api := humago.New(mux, humaConfig())
	routes := actor.NewRoutes(api, deps.Authenticate)
	balance.Register(routes, balances)
	division.Register(routes, divisions)
	employee.Register(routes, employees)

	return &App{Handler: httpserver.Wrap(mux), API: api, Probe: probe, divisions: divisions, employees: employees}, nil
}

func humaConfig() huma.Config {
	config := huma.DefaultConfig("HRIS API", "1")
	// No documentation or schema route is served (S24). cmd/openapi writes the contract.
	config.OpenAPIPath, config.DocsPath, config.SchemasPath = "", "", ""
	config.CreateHooks = nil // the default hook adds a $schema field to every answer
	config.RejectUnknownQueryParameters = true
	config.Transformers = []huma.Transformer{apierror.AddRequestID}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", Description: "Opaque session token (ADR 0010)"},
	}
	return config
}

// NewLogger makes the process logger. JSON escapes control characters in every value (S26).
func NewLogger(config Config) *slog.Logger {
	if config.LogJSON {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
```

- `cmd/openapi` calls `New(Deps{})`. So a constructor never opens a connection and never reads a table.
- `apierror.Install()` runs before the first registration, because Huma computes the validation texts and the error schema then.
- `CreateHooks = nil` removes a hook of `huma.DefaultConfig` that adds a `$schema` field to every answer.

## `config.go`

```go
package app

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the environment of the API and the worker. A secret never has a default (S04).
type Config struct {
	Addr        string
	DatabaseURL string
	RedisURL    string
	MaxConns    int32
	Drain       time.Duration
	LogJSON     bool
}

// LoadConfig reads the environment and names every missing variable at once.
func LoadConfig() (Config, error) {
	var missing []error
	need := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, fmt.Errorf("%s is not set", name))
		}
		return value
	}
	config := Config{
		Addr:        os.Getenv("API_ADDR"),
		DatabaseURL: need("DATABASE_URL"),
		RedisURL:    need("REDIS_URL"),
		MaxConns:    10,
		LogJSON:     os.Getenv("LOG_FORMAT") == "json",
	}
	if config.Addr == "" {
		config.Addr = "127.0.0.1:3200"
	}
	if raw := os.Getenv("DB_MAX_CONNS"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 1 {
			missing = append(missing, errors.New("DB_MAX_CONNS is not a positive number"))
		}
		config.MaxConns = int32(n)
	}
	if raw := os.Getenv("API_DRAIN"); raw != "" {
		drain, err := time.ParseDuration(raw)
		if err != nil || drain < 0 {
			missing = append(missing, errors.New("API_DRAIN is not a duration such as 5s"))
		}
		config.Drain = drain
	}
	return config, errors.Join(missing...)
}
```

## Global middleware

`httpserver.Wrap` builds the chain (`platform-request.md`), from outside to inside: request id → log → recover → headers → limits →
error body for 404 and 405 → `ServeMux` → Huma → route group → handler.

A middleware for one operation goes into `Middlewares` of that operation. A middleware for a group goes to `UseMiddleware` of the
group.

## Contract test: `contract_test.go`

```go
package app_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// An operation without a declared access is closed at run time (S01). This test finds it earlier (H08).
func TestEveryOperationDeclaresItsAccess(t *testing.T) {
	a, err := app.New(app.Deps{})
	require.NoError(t, err)

	for path, item := range a.API.OpenAPI().Paths {
		for method, op := range map[string]*huma.Operation{
			"GET": item.Get, "POST": item.Post, "PUT": item.Put, "PATCH": item.Patch, "DELETE": item.Delete,
		} {
			if op == nil {
				continue
			}
			name := method + " " + path
			access := op.Extensions[actor.KeyExtension]
			switch {
			case strings.HasPrefix(path, "/hr/"):
				key, isKey := access.(permission.Key)
				_, isReference := op.Extensions[actor.ReferenceExtension].(permission.Reference)
				require.NotEqual(t, isKey, isReference, "%s needs a key or a reference", name)
				if isKey {
					def, known := permission.Lookup(key)
					require.True(t, known, "%s names the unknown key %s", name, key)
					want := permission.Company
					if strings.HasPrefix(path, "/hr/group/") {
						want = permission.Group
					}
					require.Equal(t, want, def.Scope, name)
				}
			case strings.HasPrefix(path, "/me/"):
				require.Equal(t, "session", access, name)
			default:
				require.Equal(t, "public", access, name)
			}
			if op.RequestBody != nil && op.RequestBody.Content["multipart/form-data"] != nil {
				require.Positive(t, op.MaxBodyBytes, "%s is an upload without a limit (S06)", name)
			}
		}
	}
}

// The web apps have one text per code. A code that the document misses reaches the user without a text (H05).
func TestContractListsEveryErrorCode(t *testing.T) {
	a, err := app.New(app.Deps{})
	require.NoError(t, err)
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
```

## Schema test: `schema_test.go`

It reads the catalog of a migrated database, so a new table without a policy or an index fails at once.

```go
package app_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

func names(t *testing.T, kit *testkit.DB, sql string) []string {
	t.Helper()
	rows, err := kit.Owner.Query(t.Context(), sql)
	require.NoError(t, err)
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return found
}

func TestEveryCompanyTableHasAForcedPolicy(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Empty(t, names(t, kit, `
		SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p')
		  AND a.attname = 'company_id' AND NOT a.attisdropped AND NOT c.relispartition
		  AND NOT (c.relrowsecurity AND c.relforcerowsecurity AND EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid))`))
}

func TestEveryForeignKeyHasAnIndex(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Empty(t, names(t, kit, `
		SELECT con.conname FROM pg_constraint con
		WHERE con.contype = 'f' AND con.connamespace = 'public'::regnamespace AND NOT EXISTS (
			SELECT 1 FROM pg_index i
			WHERE i.indrelid = con.conrelid AND i.indpred IS NULL
			  AND (i.indkey::int2[])[0:cardinality(con.conkey) - 1] @> con.conkey)`))
}

// A unique rule without the Company tells one Company about another, and a policy does not cover it (ADR 0009).
func TestEveryUniqueRuleOfCompanyDataStartsWithTheCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Empty(t, names(t, kit, `
		SELECT i.indexrelid::regclass::text FROM pg_index i
		JOIN pg_class c ON c.oid = i.indrelid
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'company_id' AND NOT a.attisdropped
		WHERE c.relnamespace = 'public'::regnamespace AND NOT c.relispartition
		  AND i.indisunique AND i.indkey[0] <> a.attnum
		  AND NOT (i.indisprimary AND i.indnkeyatts = 1)`)) // a random id tells nothing
}

// The policy sits on the parent. A partition that hris_app reads directly has none (D21).
func TestNoPartitionIsOpenToTheApplication(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Empty(t, names(t, kit, `
		SELECT relname FROM pg_class
		WHERE relispartition AND relkind = 'r'
		  AND has_table_privilege('hris_app', oid, 'SELECT, INSERT, UPDATE, DELETE')`))
}

// An ENUM, a numeric, or an array never becomes an index condition under a policy (D20).
func TestIndexesOfCompanyDataUseTypesThatWorkUnderAPolicy(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Empty(t, names(t, kit, `
		SELECT DISTINCT i.indexrelid::regclass || '.' || a.attname FROM pg_index i
		JOIN pg_class c ON c.oid = i.indrelid AND c.relrowsecurity
		JOIN pg_class x ON x.oid = i.indexrelid JOIN pg_am m ON m.oid = x.relam AND m.amname = 'btree'
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = ANY (i.indkey)
		JOIN pg_type t ON t.oid = a.atttypid
		WHERE c.relnamespace = 'public'::regnamespace
		  AND (t.typtype = 'e' OR t.typcategory = 'A' OR t.typname IN ('numeric', 'jsonb'))`))
}
```
