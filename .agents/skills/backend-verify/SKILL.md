---
name: backend-verify
description: 'Required gate before you call backend work done: lint, tests with -race, sqlc diff, govulncheck, OpenAPI regeneration, type check of both web apps, rule script. Use before "done", "selesai", a push, or a PR, and for "CI lolos?". Task work runs the module tests only.'
---

# Backend Quality Gate

"Done" is valid only with output from commands that ran in this session. A one-line change can break the contract or the generated
queries, and a web app would find it later. `AGENTS.md` → Definition of done (backend) owns the commands.

## Bounded verification

- While working: `go -C apps/api test ./internal/modules/<feature>/...`. This is the task `Verification`. Never run the full suite
  here.
- At the end: the full gate below, once, on the final code, in `branch-finish` or O7.
- After a small fix: the steps whose inputs changed. Say which older evidence you reused.
- Documentation-only or skill-only changes: no build and no app tests. The merge still needs the checks of
  `AGENTS.md` → Definition of done (docs, skills, scripts).

## Full gate

The script runs the steps in order from the repo root and stops at the first failure. Exit codes: 1 = a step failed, 2 = bad
arguments or
no `apps/api`. `--only` and `--skip` do not combine.

```bash
bun .agents/skills/backend-verify/scripts/backend-verify.ts                          # all steps
bun .agents/skills/backend-verify/scripts/backend-verify.ts --skip vuln,openapi,web  # name the irrelevant steps
bun .agents/skills/backend-verify/scripts/backend-verify.ts --only lint,test
```

| Step | Command | Rules |
|---|---|---|
| `lint` | `golangci-lint run ./...`, then `golangci-lint fmt --diff` | G01–G15, C04, C07 |
| `sqlc` | `go tool sqlc diff` | D06 |
| `test` | `go test -race ./...`: modules, contract, schema, imports | T01–T11, H08, D13, D16, D20, D21, A03 |
| `vuln` | `govulncheck ./...`; only when dependencies changed | S08, G15 |
| `openapi` | `bun turbo run openapi --filter=@hris/api`, then the diff of `openapi.json` | H07 |
| `web` | `bun turbo run check --filter=...@hris/api`: the packages, `hr-web`, and `employee-web` | H06 |
| `rules` | `check-backend-rules.ts` | A01–A04, A06, C08, D03, D07, D10, D16–D18, G01, G03, G10, G16, H01, H05, H08, S01, S09 |

A step may be skipped only when it is clearly irrelevant. Name the reason in the report. Also check what no command sees:

- A migration changed → up, down, and up again ran (`backend-database`).
- A status, balance, list, or Company path changed → its T07–T10 tests exist.
- `openapi.json` changed → the diff shows only the intended change, and a `/me/*` change is additive after the first native release.

k6 is not part of this gate (T12).

## When a step fails

| Fails at | Usual cause | Action |
|---|---|---|
| lint `gosec` G115 | integer conversion | A type that needs none, or a range check (G04) |
| lint `errcheck`, `errorlint` | ignored or compared error | G06 |
| lint `depguard`, `forbidigo` | forbidden import or call | The message names the replacement |
| `fmt --diff` | not formatted | `golangci-lint fmt` |
| sqlc diff | generated code is old | `go tool sqlc generate`, commit `internal/store/` |
| test: connection refused, or a variable is not set | PostgreSQL, Redis, or the environment | Fix the environment. Never skip a test |
| test: permission denied for table | missing grant | A new migration (`../backend-database/references/troubleshooting.md`) |
| `TestEveryOperationDeclaresItsAccess` | no key, unknown key, or wrong scope | `routes.go` (H08) |
| `TestEveryCompanyTableHasAForcedPolicy` | new table without a policy | D16 |
| `TestEveryUniqueRuleOfCompanyDataStartsWithTheCompany` | `UNIQUE (code)` on Company data | `UNIQUE (company_id, code)` (D13) |
| `TestIndexesOfCompanyDataUseTypesThatWorkUnderAPolicy` | an index over an ENUM, array, or `numeric` column | `TEXT` with a `CHECK`, or no index (D20) |
| `WARNING: DATA RACE` | shared memory | C02. Never remove `-race` |
| govulncheck | vulnerable function is called | Update that module only, in one commit |
| openapi: unexpected diff | another change was not committed, or a DTO changed by accident | Read the diff first |
| web | breaking change | Restore compatibility, or fix both apps (H06) |
| rules | see the message | Fix the code, not the script |

Never get green with `nolint`, `t.Skip`, a removed assertion, or a weaker config (T05).

## The rule script

`check-backend-rules.ts` reads the Go sources, the migrations, and `queries.sql` without a compiler. `--candidates` also prints
lines that need a human: `go`
statements (C03), `fmt.Sprintf` in a repository (D04), `LIKE` and array operators (D20), and `SECURITY DEFINER` (D16). `--root
<dir>` scans another folder; use it for probes in `/tmp/<topic>/`. Without `apps/api`, it says that
there is nothing to check and exits 0. When an ADR changes the layout, change the script and its test in the same commit:
`bun test ./.agents/skills/backend-verify`.

## Report

```
Backend verification:
- lint ✅  sqlc ✅ (2 new queries)  test ✅ (42 passed, -race)
- vuln ⏭️ skipped: no dependency change
- openapi ✅ +1 operation: POST /hr/employees/{id}/suspend
- web ✅ hr-web, employee-web, packages
- rules ✅
```

If a step failed or could not run, put that into the first line and do not call the work done.

A check finds a function by its name and its receiver. Its result never depends on the order of the files: test a new check with
many files that share a name (L005).
