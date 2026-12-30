# Dependencies and Tools

The files are the source: `apps/api/go.mod`, `.golangci.yml`, `sqlc.yaml`, `package.json` (planned, `bootstrap.md`). This page
holds the
decisions behind them.

## Add a module (G15)

1. Look in the standard library of the Go version in `go.mod`: `uuid`, `slices`, `maps`, `cmp`, `net/netip`, `log/slog`,
   `testing/synctest`. Then look in `internal/platform/`.
2. Check the module: last release, open security reports, license, and what it pulls in (`go mod graph`).
3. `go get <module>@<version>`, use it, then `go mod tidy`. Commit `go.mod` and `go.sum`.
4. Read the documentation of **this** version: `go doc <package>.<Name>`, or its source in the module cache. Do not write an API
   from memory.
5. Run `go mod verify` and `govulncheck ./...`. Say in the PR why nothing existing is enough.

A new license type, a fork through `replace`, and a cgo module need the owner's approval.

## Inventory

`go version -m bin/api` prints every module and version inside a built program. Keep the output with each release: it answers "do
we run the
broken version?" in a minute. Add a signed SBOM file when a customer or an auditor asks for one.

## Update

- `go list -m -u all` shows newer versions. Update one topic per commit. Read the changelog of `pgx`, `river`, `huma`, and
  `goose`: they can
  change the behavior in a minor version.
- River can bring a new migration. Compare the output of its command with ours (`backend-jobs` → `references/setup.md`).
- A new `sqlc` changes the header of every generated file. Regenerate in a commit of its own.
- After a change of the Go version, fix new findings of the linter. Never remove a rule.

## Decisions

| Part | Decision |
|---|---|
| UUID | the standard package `uuid`. `pgx`, Huma, and `encoding/json` handle it without an adapter. `depguard` refuses another one |
| Validation | tags of Huma and `Resolve`. No second validation library |
| Mocks | none. Real PostgreSQL, and small hand-written fakes for outside systems (T04) |
| Zones and dates | `time` with the embedded zone data (`time/tzdata`), and `platform/localtime` |
| Schedules | a small type with `Next(time.Time) time.Time`. No cron library (`backend-jobs`) |
| Config | `os.Getenv` in one function. No config library |
| Linter | installed on the machine and in CI with the same version |

## Turbo

Bun and Turbo call Go through the scripts of `apps/api/package.json`. Go caches builds and tests itself. `-count=1` forces a fresh
test run.
