# Rules A and E: Architecture and Errors

## A01: Module layout

ADR 0006 owns the layout. One folder per feature, also when both route groups use it.

```
internal/modules/<feature>/
├─ module.go        # package doc (owns, depends on), Service struct, New
├─ routes.go        # Register(actor.Routes, *Service): every operation with its access
├─ handlers_hr.go   # /hr/* handlers
├─ handlers_me.go   # /me/* handlers, only when employees use the feature
├─ service.go       # business rules, transactions, audit
├─ repository.go    # the only Go file with SQL
├─ dto.go  errors.go  jobs.go
├─ queries.sql      # source of sqlc
├─ internal/store/  # sqlc output, never edited
└─ service_test.go  http_test.go
```

- Export only what another package uses today: `Service`, `New`, `Register`, `AddWorkers`, the DTOs, and the errors.
- A file above the limit splits by topic: `service_transfer.go`, `repository_list.go`, `dto_report.go`. It never becomes a
  new kind of layer (`utils.go`, `helpers.go`).
- Shared code moves to `internal/platform/` when a second module needs it, and only when it knows no business rule.

## A02: Talk to another module through its service

```go
// ❌ employee reads the table of division
tx.QueryRow(ctx, `SELECT id FROM divisions WHERE id = $1`, id)

// ✅ employee asks the owner, inside its own transaction
s.divisions.RequireActive(ctx, tx, a.CompanyID, in.DivisionID)
```

The compiler blocks `internal/store` and unexported names. It does not see SQL text. `check-backend-rules.ts` finds a table that
two modules
write; the review checks the reads.
Three uses of a foreign table are allowed, because they couple no code: a foreign key, a join that only shows the name of
a record that this module already holds, and a guard of a retention query (D11).

## A03: Direction

```mermaid
flowchart TD
  C[cmd/*] --> AP[internal/app]
  AP --> M[internal/modules/*]
  M -->|exported service| M
  M --> P[internal/platform/*]
  AP --> P
  T[platform/testkit, tests only] --> AP
```

- `platform` is the stable bottom: many packages depend on it, and it depends on none of ours above it. When a platform
  package needs a business fact, invert the call: the package declares a function type or a small interface, and
  `internal/app` passes the module's method. `actor.Authenticator` is the example.
- The Go compiler refuses an import cycle. When A needs B and B needs A, move the shared part to a third module, or turn
  one direction into a job (`../cross-module.md`).
- `testkit` is the one exception: it imports `internal/app`. So a test that uses it is in the external package
  `<feature>_test`, or the compiler reports a cycle.
- `internal/archtest` checks the direction. The code is below.

## A04: Layers

| Layer | Does | Does not |
|---|---|---|
| handler | `actor.From`, `Require`, one service call, wrap the answer | business decisions, SQL, loops over data, transactions |
| service | business rules, transactions, calls to other modules, audit, `InsertTx` | import `net/http` or Huma, choose a status code, hold SQL |
| repository | one SQL operation per function, `pgx.ErrNoRows` and constraints → business errors | business decisions, transactions, calls to other modules |

A service may return an `*apierror.ErrorBody` for a wrong field, because `apierror.ValidationFailed` is the shared type of
a validation error. Every other status belongs to `toAPIError`.

## A05: Repository functions

```go
func find(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.Division, error)
```

They are unexported functions, not methods of a struct: there is no state to hold. They take `pgx.Tx` and not the pool, so
nobody can read Company data outside a transaction (D16).

## A06: Wiring

`internal/app` builds every service in the order of its dependencies and registers its operations. A package variable is
allowed for a constant table (a sort whitelist, the key registry) that nothing changes after the start. A pool, a client, a
cache, a mutex, or a counter in a package variable is not: tests would share it, and nobody sees the dependency.

## A07: Interfaces

An interface with one implementation adds a jump for the reader and hides nothing: there is one database, and tests use it
(T04). Declare an interface in the **consumer**, small, when a real and a fake variant exist: mail, storage, an external
API (`../../../backend-testing/references/external-io.md`). Return concrete types.

| Term | Form in this repo |
|---|---|
| Port | a small interface or function type in the package that uses it |
| Adapter | the implementation, in `internal/platform/<part>/` |
| Composition root | `internal/app` |
| Unit of work | the function that you pass to `db.InCompany` |

## E01: Errors of a module

`errors.go` declares what can go wrong in business words (`ErrNotActive`, not `ErrUpdateZeroRows`) and maps it once. A
value (`errors.New`) is enough when the caller only asks "which one". Use a type with fields when the answer needs a value.
Code: `../../../backend-module/templates/02-errors-dto.md`.

## E02: Unknown errors stay unknown

```go
// ❌ every database problem becomes "code is taken"
if err != nil {
	return ErrCodeTaken
}

// ✅ only the named constraint does
if db.IsConstraint(err, "divisions_code_active_uq") {
	return ErrCodeTaken
}
return err
```

`toAPIError` ends with `apierror.From(err)`. It maps a deadline and a cancelled statement to 504 and leaves the rest. Huma
then answers 500, and `apierror` logs the cause with the request id.

## E03: The constraint decides

Another request can write between your `SELECT` and your `INSERT`. Insert, and map the violation by the constraint name. A
table with two unique rules then gives two different errors.

## E04: No internals in an answer

The client gets a stable `code`, an Indonesian `message`, and the request id. It never gets SQL, a table name, a path, or the
value that it sent. Huma's own error holds the submitted value; `apierror` drops it.

## E05: Log once

Return the error up with context (`fmt.Errorf("list divisions: %w", err)`). The boundary logs it: the error handler for a
request, River for a job, `main` for the start.

## `internal/archtest/imports_test.go`

```go
// Package archtest checks the import rules that the compiler does not check (ADR 0006).
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	modules  = "hris/api/internal/modules/"
	platform = "hris/api/internal/platform/"
)

func TestImportsFollowTheLayers(t *testing.T) {
	var found []string
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			target, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if reason := forbidden(filepath.ToSlash(path), target); reason != "" {
				found = append(found, path+" imports "+target+": "+reason)
			}
		}
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, found)
}

func forbidden(path, target string) string {
	parts := strings.Split(strings.TrimPrefix(path, "../"), "/")
	name := parts[len(parts)-1]
	switch parts[0] {
	case "platform":
		if parts[1] != "testkit" && (strings.HasPrefix(target, modules) || target == "hris/api/internal/app") {
			return "platform knows no module"
		}
	case "modules":
		if target == "hris/api/internal/app" || target == platform+"testkit" {
			return "a module does not know the app or the test kit"
		}
		// A long file splits into service_<topic>.go and so on (A01), and the part keeps the rules of its layer.
		layer, _, _ := strings.Cut(strings.TrimSuffix(name, ".go"), "_")
		if strings.HasSuffix(target, "/internal/store") && layer != "repository" && layer != "service" && layer != "dto" {
			return "only the repository, the service, and the DTO mapping know the rows"
		}
		if (layer == "service" || layer == "repository") && (target == "net/http" || strings.HasPrefix(target, "github.com/danielgtaylor/huma")) {
			return "a service and a repository know no HTTP"
		}
		if layer == "handlers" && strings.HasPrefix(target, "github.com/jackc/pgx") {
			return "a handler knows no database"
		}
	}
	return ""
}

func TestSplitFilesKeepTheRulesOfTheirLayer(t *testing.T) {
	const module, store = "../modules/leave/", modules + "leave/internal/store"
	for path, target := range map[string]string{
		"service_report.go": "net/http", "repository_list.go": "net/http", "handlers_hr.go": "github.com/jackc/pgx/v5", "jobs.go": store,
	} {
		require.NotEmpty(t, forbidden(module+path, target), path)
	}
	for path, target := range map[string]string{"repository_list.go": store, "dto_report.go": store, "handlers_hr.go": "net/http"} {
		require.Empty(t, forbidden(module+path, target), path)
	}
}
```
