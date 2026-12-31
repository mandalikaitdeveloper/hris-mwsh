# Plan: setup of the Group, the Companies, and the organization

Date: 2026-12-31 · Branch: `feature/group-company-setup` (flow §2.0) · Tier: Full
Modules: [company](../modules/company/README.md), [organization](../modules/organization/README.md), [auth](../modules/auth/README.md) · Apps: `hr-web`

## Change brief

After `cmd/bootstrap` on an empty database, nobody can do anything in the Group mode. This job makes the whole first setup possible in `hr-web`:
the name of the Group, the Companies with their logo, Divisions, Positions, Jabatan with rights, Group roles, and the first people.

- Rights move from named roles to the Jabatan of a Company, and to Group roles ([ADR 0025](../architecture/0025-company-roles-and-group-roles.md)).
- A logo goes straight from the browser to the storage ([ADR 0024](../architecture/0024-file-storage.md)).
- Ready: 2026-12-31, user, in both module READMEs.
- Non-goals: the employee record, a second holder of the system role (BR30 of `auth`), approval by rank, any daily work.

Assumptions that the approval accepts:

- A Company is never deleted. A deactivation needs a reason from a fixed list, and so does each change of rights.
- A logo is a JPEG or PNG of at most 2 MB.
- Limits: 10 levels and 500 Divisions, 2 000 Jabatan per Company, 50 Positions, 100 Group roles, 100 Companies in the setup summary.
- A Company admin does not learn that a person has access in another Company.
- An HR person with "Kelola Pengguna" gives only a Jabatan whose rights that person holds (BR9).
- The Jabatan belongs to the Account. The employee module decides later how an Employee gets one.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | contract | migration, auth | `apps/api/migrations/`, the new module `organization` in `apps/api/internal/modules/`, `apps/api/internal/modules/auth/`, `apps/api/internal/platform/testkit/`, `apps/api/cmd/seed/`, `apps/api/cmd/bootstrap/`, `apps/api/sqlc.yaml` | `backend-database`, `backend-auth`, `backend-module`, `backend-testing` | A02, A03, D01, D02, D13, D16, S09, S25 | schema and policy tests, then `go -C apps/api test ./migrations/... ./internal/modules/auth/... ./internal/modules/organization/... ./cmd/...`; the test of AC12 fails first | – |
| T2 | contract | permission registry, platform, wiring | `apps/api/internal/platform/permission/`, `apps/api/internal/platform/db/`, `apps/api/internal/platform/apierror/`, `apps/api/internal/app/`, `apps/api/openapi.json` | `rbac`, `backend-module`, `backend-testing` | S01, S27, H05, H08, A06, D09 | `go -C apps/api test ./internal/platform/... ./internal/app/...`; the registry walk and the caller list of `db.InCompanies` fail first | T1 |
| T3 | be-company | endpoints | `apps/api/internal/modules/company/`, without the logo | `backend-endpoint`, `backend-database`, `backend-testing` | S01, S02, S09, S14, D10, D12, H01, T02, T07, T10 | `go -C apps/api test ./internal/modules/company/...` (fails first) | T2 |
| T4 | be-org | endpoints | module `organization`: Divisions, Positions, Jabatan | `backend-endpoint`, `backend-database`, `backend-testing` | S01, S02, S09, D11, D12, D13, D14, T07, T09, T10 | `go -C apps/api test ./internal/modules/organization/...` (fails first) | T2 |
| T5 | be-org | endpoints, rights | the same folder: rights, Group roles, give and take, options | `rbac`, `backend-endpoint`, `backend-testing` | S14, S27, D14, S02, S15, T07, T11 | the same tests, with each path of `flow.md` → Who may give which right (fails first) | T4 |
| T6 | be-org | endpoints | the same folder: copy | `backend-endpoint`, `backend-database`, `backend-testing` | D03, D09, D14, S14, T07 | the same tests; two copies at once leave one structure (fails first) | T5 |
| T7 | be-people | endpoints | `apps/api/internal/modules/auth/`: people of both modes, `apps/api/cmd/seed/` | `backend-auth`, `rbac`, `backend-endpoint`, `backend-testing` | S01, S05, S09, S14, S15, S28, D10, T07, T10 | `go -C apps/api test ./internal/modules/auth/... ./cmd/seed/...` (fails first) | T3, T5 |
| T8 | be-people | endpoint | `apps/api/internal/modules/auth/`: setup summary | `backend-endpoint`, `backend-testing` | S01, D09, T09 | the same tests; a fixed number of statements per Company (fails first) | T7 |
| T9 | be-files | platform, jobs | the new package `filestore` in `apps/api/internal/platform/`, `apps/api/go.mod`, `apps/api/go.sum`, `apps/api/.env.example` | `file-upload`, `backend-jobs`, `backend-testing` | A07, C04, D16, G15, J02, J03, S04, S19, S23 | the probe of N3 on the real bucket, then `go -C apps/api test ./internal/platform/filestore/...` (fails first) and `govulncheck` | T2 |
| T10 | be-files | endpoints | `apps/api/internal/modules/company/`: logo | `file-upload`, `backend-endpoint`, `backend-testing` | C01, D03, S02, S06, S09, S15, S19, S22, T07, T11 | `go -C apps/api test ./internal/modules/company/...` (fails first) | T3, T9 |
| T11 | ui | shared components | `packages/ui/src/`: `DataTable` with pager, select, combobox, radio group, textarea, status badge, stepper, tree rows | `frontend-ui`, `frontend-testing` | FU01, FU02, FU05, FU10 | the tests of `packages/ui`, and the type check of both apps | – |
| T12 | fe-a | shell | `apps/hr-web/src/components/layout/`, `apps/hr-web/src/server/`, `apps/hr-web/src/features/session/` | `frontend-ui`, `frontend-auth`, `rbac`, `frontend-testing` | FS01, FS12, FA06, FT05 | the layout tests: an entry hides without its right, a switch keeps the same list (DS-HR04) (fails first) | T3 |
| T13 | fe-a | screens | feature `company` of `apps/hr-web` and its routes | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-api-client` | FD04, FD11, FF02, FF06, FS01, FU04, FU11 | the feature tests (fails first); `visual: Companies, detail, profile` | T11, T12 |
| T14 | fe-b | screens | feature `organization` of `apps/hr-web`: structure, Positions, and their routes | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-api-client` | FD04, FD11, FF06, FF08, FS01, FU04, FU05 | the feature tests (fails first); `visual: structure in both modes, Positions` | T4, T11, T12 |
| T15 | fe-b | screens | the same feature: rights editor, Group roles | `frontend-forms`, `frontend-ui`, `rbac`, `frontend-testing` | FS09, FS12, FD11, FU05 | the feature tests: levels, ticks, a right that cannot be given (fails first); `visual: rights` | T5, T14 |
| T16 | fe-b | screens | the same feature: copy wizard | `frontend-forms`, `frontend-ui`, `frontend-testing` | FF06, FF08, FS09 | the feature tests (fails first); `visual: copy` | T6, T15 |
| T17 | fe-a | screens | feature `account` of `apps/hr-web` and its routes | `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-auth`, `frontend-testing` | FF09, FS01, FS11, FS14, FF08, FU04 | the feature tests: the search is not in the URL, the link shows once (fails first); `visual: people, person` | T7, T13 |
| T18 | fe-a | screens | feature `company`: logo; `apps/hr-web/src/start.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/.env.example` | `file-upload`, `frontend-security-review`, `frontend-testing` | FS03, FS08, FS13, FA10 | the feature and header tests: a failed transfer keeps the old logo (fails first); `visual: logo` | T10, T17 |
| T19 | fe-a | screens | the start page of the Group | `frontend-ui`, `frontend-testing` | FU04, FS01, FD06 | the feature tests: each step state (fails first); `visual: Group start` | T8, T18 |
| T20 | docs | docs | `docs/modules/`, `docs/product-context.md`, `docs/prd/README.md`, `docs/architecture/`, `docs/conventions/privacy.md`, `docs/qa/`, `docs/uat/`, `docs/DESIGN.md`, `AGENTS.md`, `.agents/skills/rbac/`, `.agents/skills/file-upload/`, `scripts/planned-paths.json` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`; status `implemented` | T6, T16, T19 |

Notes:

- N1: T1 adds every migration of the job: the role split, `divisions`, `positions`, `group_profile`, the columns of `companies` and `accounts`, and
  `file_uploads`. So no parallel track writes `apps/api/migrations/`. The sign-in behaves as before at the end of T1, except BR12.
- N2: T2 registers every key with its catalog text, and wires the constructors of all modules. A parallel track then registers its operations inside its own
  `routes.go`. Each track regenerates `openapi.json` for its own tests and does not commit it. The coordinator regenerates and commits it at each merge. That commit is
  the new Contract SHA for the `fe` tasks that wait for it.
- N3: The probe checks a signed `PUT`, a wrong size, a wrong type, CORS from the local origin, and a signed `GET`. It needs a development bucket with keys in
  `apps/api/.env`, made by the user. Without them T9 builds against the fake, the probe stays open, and the merge waits for it.
- N4: Lock order of `docs/modules/organization/flow.md` → Locks. A review of T5 and T7 checks it first.
- N5: The names of the holders on the rights page come through a function that `internal/app` passes to `organization`. T2 adds the parameter, T7 the real function.

## Proof of each rule

| Rule | Task | Proof |
|---|---|---|
| company AC1, AC7 | T3, T8, T19 | HTTP tests; UAT from an empty database |
| company AC2 to AC6 | T3, T13 | HTTP tests; component test of the field message |
| company AC8, AC9 | T10, T18 | HTTP test with a false image; the fake storage fails |
| company AB1 to AB3 | T10 | HTTP tests with the fake |
| company AB4 | T3 | ten parallel changes at one version |
| organization AC1 to AC4, AC6, AC15 | T4, T14 | HTTP tests; component tests of the messages |
| organization AC5, AC8, AC9, AC13, AC18, AC19 | T5, T15 | HTTP tests of each path of the diagram |
| organization AC7 | T7, T17 | an actor with only the people rights finishes the task; UAT |
| organization AC10, AC16, AC17 | T7, T17 | HTTP tests; UAT with two Companies |
| organization AC11, AC12 | T1 | HTTP tests of the sign-in and of the Company context |
| organization AC14 | T6, T16 | HTTP test with one common Division |
| organization AB1 | T4, T5, T7 | isolation test per operation |
| organization AB2 | T4 | ten rounds of two moves that would form a cycle |
| organization AB3, AB4 | T5, T6 | HTTP tests |
| organization AB5 | T1, T5 | HTTP test and a raw SQL write |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract | `claude:opus` | `feature/group-company-setup` | the paths of T1 and T2 | the web apps, `packages/`, `docs/` |
| be-company | `claude:opus` | `feature/group-company-setup-company` | `apps/api/internal/modules/company/` | the other modules, `platform/`, `app/`, migrations |
| be-org | `claude:opus` | `feature/group-company-setup-org` | the folder of the module `organization` | the same |
| be-people | `claude:opus` | `feature/group-company-setup-people`, after T3 and T5 merged | `apps/api/internal/modules/auth/`, `apps/api/cmd/seed/`, the one line of N5 in `apps/api/internal/app/` | the other modules, `platform/`, migrations |
| be-files | `PENDING` | `feature/group-company-setup-files` | the paths of T9; `apps/api/internal/modules/company/` for T10, after T3 merged | the other modules, `app/`, migrations |
| ui | `PENDING` | `feature/group-company-setup-ui` | `packages/ui/`, without `package.json` | the apps, the other packages |
| fe-a | `claude:opus` | `feature/group-company-setup-fe-a` | `apps/hr-web/` without the feature `organization` and its routes | `packages/`, `apps/employee-web/`, `apps/api/` |
| fe-b | `claude:opus` | `feature/group-company-setup-fe-b` | the feature `organization` of `apps/hr-web` and its routes | every other path |
| docs | this session | `feature/group-company-setup`, after the tracks merge | the paths of T20, `apps/api/openapi.json` and the route tree at each merge, each `package.json` and `bun.lock`, the ledger, the review records | source code |

## Execution Context

- Execution mode: `PENDING`
- Session environment: `Env: local-dev · Harness: orca 1.4.328 · Session: claude:opus-5.6`
- Transport: `orca`; reviews by `cli`, read-only, as in the earlier jobs of this repo
- Orchestrator: this session, `claude:opus-5.6`
- Doc author: `claude:opus-5.6`
- Doc reviewer: `codex:gpt-6-luna`, effort medium (user)
- Main executor (contract): `claude:opus` (user)
- Parallel executors: `be-company`, `be-org`, `be-people` = `claude:opus` (user, "both API tracks"); `fe-a`, `fe-b` = `claude:opus` (user, the hr-web track);
  `be-files`, `ui` = `PENDING`
- Code reviewer: `codex:gpt-6-luna`, effort medium (user)
- Review cap: 5
- Finish: local merge after the `ya` of the user; no remote
- GitHub tracking: `no`, no remote
- UAT: runs, in the live Orca browser with `claude:haiku`, effort high
- Team mode: `solo`
- Positions: `SA=Owner; ARC=Owner; BE=Owner; FE=Owner; QA=Owner`
- QA report: docs/qa/2026-12-31-group-setup.md, written in T20
- Contract SHA: `PENDING`
- Fork SHA (track worktrees start here): `PENDING`
- Base commit: `f14700c`
- Environment per track: `PENDING`. One Go run with `-race` at a time. The disk had 4.8 GB free on 2026-12-31; flow §6.1 asks for 8 GB before one more worker

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN | – | codex:gpt-6-luna | 6cda19f → r3 | read-only CLI | 0 | r1 to r3; the last medium finding rejected with evidence (`docs/reviews/2026-12-31-group-setup-design-r1.md`, `-r2.md`, `-r3.md`) |

## Record

UAT: `PENDING`
