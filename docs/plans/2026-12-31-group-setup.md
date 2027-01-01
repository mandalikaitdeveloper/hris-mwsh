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
| T22 | be-org | service, error mapping | module `organization`; `apps/api/internal/platform/apierror/` | `backend-database`, `backend-testing` | A02, D09, D16, E02, S22, T09 | `go -C apps/api test ./internal/modules/organization/... ./internal/platform/apierror/...` (fails first) | T6 |
| T7 | contract | endpoints | `apps/api/internal/modules/auth/`: people of both modes, `apps/api/cmd/seed/` | `backend-auth`, `rbac`, `backend-endpoint`, `backend-testing` | S01, S05, S09, S14, S15, S28, D10, T07, T10 | `go -C apps/api test ./internal/modules/auth/... ./cmd/seed/...` (fails first) | T3, T5, T21, T22 |
| T21 | contract | endpoint | `apps/api/internal/modules/auth/`: the session answer | `rbac`, `backend-auth`, `backend-testing` | S27, H06, T02 | `go -C apps/api test ./internal/modules/auth/...`; the test of the open references fails first | T3 |
| T8 | contract | endpoint | `apps/api/internal/modules/auth/`: setup summary | `backend-endpoint`, `backend-testing` | S01, D09, T09 | the same tests; a fixed number of statements per Company (fails first) | T7 |
| T9 | be-files | platform, jobs | the new package `filestore` in `apps/api/internal/platform/`, its config, worker, and schedule in `apps/api/internal/app/`, `apps/api/go.mod`, `apps/api/go.sum`, `apps/api/.env.example` | `file-upload`, `backend-jobs`, `backend-testing` | A07, C04, D16, G15, J02, J03, S04, S19, S23 | the probe of N3 on MinIO, then `go -C apps/api test ./internal/platform/filestore/...` (fails first) and `govulncheck` | T2 |
| T10 | be-company | endpoints | `apps/api/internal/modules/company/`: logo | `file-upload`, `backend-endpoint`, `backend-testing` | C01, D03, S02, S06, S09, S15, S19, S22, T07, T11 | `go -C apps/api test ./internal/modules/company/...` (fails first) | T3, T9 |
| T11 | ui | shared components | `packages/ui/src/`: `DataTable` with pager, select, combobox, radio group, textarea, status badge, stepper, tree rows, submit button with its line; the new `submit-state.ts` in `packages/web-core/src/` | `frontend-ui`, `frontend-testing` | FU01, FU02, FU05, FU10 | `bun run --cwd packages/ui test`: keyboard and names of each new part (fails first), then `bun turbo run check --filter=./apps/*-web` | – |
| T12 | fe-a | shell | `packages/web-core/src/messages.ts` (a text for each of the 8 new error codes), `apps/hr-web/src/components/layout/`, `apps/hr-web/src/server/`, `apps/hr-web/src/features/session/` | `frontend-ui`, `frontend-auth`, `rbac`, `frontend-testing` | FS01, FS12, FA06, FT05 | `bun run --cwd apps/hr-web test src/components/layout`: an entry hides without its right, a switch keeps the same list (DS-HR04) (fails first) | T3 |
| T13 | fe-a | screens | feature `company` of `apps/hr-web` and its routes | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-api-client` | FD04, FD11, FF02, FF06, FS01, FU04, FU11 | `bun run --cwd apps/hr-web test src/features/company`: a taken code shows at its field, the status dialog needs a reason (fails first); `visual: Companies, detail, profile` | T11, T12 |
| T14 | fe-b | screens | feature `organization` of `apps/hr-web`: structure, Positions, and their routes | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-api-client` | FD04, FD11, FF06, FF08, FS01, FU04, FU05 | `bun run --cwd apps/hr-web test src/features/organization`: each 409 shows its text, a delete asks first (fails first); `visual: structure in both modes, Positions` | T4, T11, T12, T21 |
| T15 | fe-b | screens | the same feature: rights editor, Group roles | `frontend-forms`, `frontend-ui`, `rbac`, `frontend-testing` | FS09, FS12, FD11, FU05 | `bun run --cwd apps/hr-web test src/features/organization`: levels, ticks, a right that cannot be given, the own Jabatan is text (fails first); `visual: rights` | T5, T14 |
| T16 | fe-b | screens | the same feature: copy wizard | `frontend-forms`, `frontend-ui`, `frontend-testing` | FF06, FF08, FS09 | `bun run --cwd apps/hr-web test src/features/organization`: the rights box needs its right, a changed source asks for a new check (fails first); `visual: copy` | T6, T15 |
| T17 | fe-a | screens | feature `account` of `apps/hr-web` and its routes | `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-auth`, `frontend-testing` | FF09, FS01, FS11, FS14, FF08, FU04 | `bun run --cwd apps/hr-web test src/features/account`: the search is not in the URL, the link shows once, a Jabatan is given and taken, ending the access and the reset ask first (fails first); `visual: people, person` | T7, T13 |
| T18 | fe-a | screens | feature `company`: logo; `apps/hr-web/src/start.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/.env.example` | `file-upload`, `frontend-ui`, `frontend-security-review`, `frontend-testing` | FS03, FS08, FS13, FA10 | `bun run --cwd apps/hr-web test src/features/company src/start.test.ts`: a failed transfer keeps the old logo, the policy allows the storage origin only (fails first); `visual: logo` | T10, T17 |
| T19 | fe-a | screens | the start page of the Group | `frontend-ui`, `frontend-testing` | FU04, FS01, FD06 | `bun run --cwd apps/hr-web test src/features/company`: each step state (fails first); `visual: Group start` | T8, T18 |
| T20 | docs | docs | `docs/modules/`, `docs/product-context.md`, `docs/prd/README.md`, `docs/architecture/`, `docs/conventions/privacy.md`, `docs/qa/`, `docs/uat/`, `docs/DESIGN.md`, `AGENTS.md`, `.agents/skills/rbac/`, `.agents/skills/file-upload/`, `scripts/planned-paths.json` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`; status `implemented` | T6, T16, T19 |

Notes:

- N1: T1 adds every migration of the job: the role split, `divisions`, `positions`, `group_profile`, the columns of `companies` and `accounts`, and
  `file_uploads`. So no parallel track writes `apps/api/migrations/`. The sign-in behaves as before at the end of T1, except BR12.
- N2: T2 registers every key with its catalog text, and wires the constructors of all modules. A parallel track then registers its operations inside its own
  `routes.go`. Each track regenerates `openapi.json` for its own tests and does not commit it. The coordinator regenerates and commits it at each merge. That commit is
  the new Contract SHA for the `fe` tasks that wait for it.
- N3: The probe checks a signed `PUT`, a wrong size, a wrong type, CORS from the local origin, and a signed `GET`. It runs against MinIO on this
  machine (user, 2026-12-31), so no bucket of the provider blocks T9 or the merge. The coordinator starts MinIO on `127.0.0.1:9000` with its data outside the repo and
  makes the bucket `hris-core-dev`. The unit tests use the fake. The same probe against IDCloudHost stays open and blocks the first deploy.
- N4: Lock order of `docs/modules/organization/flow.md` → Locks. A review of T5 and T7 checks it first.
- N5: The names of the holders on the rights page come through a function that `internal/app` passes to `organization`. T2 adds the parameter, T7 the real function.
- N7: From `02cebea` until T12, the type check of the web apps fails: 8 new error codes have no text in `packages/web-core/src/messages.ts`. T12 fixes it first.
- N8: The owner changed DS-O04 on 2026-12-31: a submit button is disabled while the form is not complete, while it sends, and after the save. T11 builds the
  shared part once. T13 to T19 use it. T20 updates the form example of the skill `frontend-dev-flow`.
- N9: `can()` of `packages/web-core` asks the session for the open references, and the session answer had none. So each options operation was 403 in `hr-web`. T21 adds
  `references` of the claimed Company, `group_references`, and `group_name`. T12 maps them into the rights of the active context.
- N10: `auth` may not read the tables of `organization`. T22 gives T7 the names of the Jabatan and the Group roles of a page of Accounts, and the Accounts with a
  Jabatan in one Company. It also maps a text with a zero byte to 422 instead of 500 (finding S1).
- N11: Six workers with full test runs brought the machine to a load of 300 on 8 cores, and tests timed out. From 21:04 on, each worker runs one heavy command at a time with
  limits (`/tmp/group-setup/spec-common.txt`). The number of workers follows the processor, not only the memory.
- N6: `fe-a` and `fe-b` are two workers of the hr-web work with separate folders, so independent tasks do not wait for each other (flow §6.1, L002). The generated
  route tree is the only common file: no track commits it, and the coordinator generates it at each merge.

## Proof of each rule

Each business rule is proved by the criteria that name it in the README. Before its security gate, a track writes the test name of each of its BR, AC,
and AB rows into `Covered by` of its report, and the coordinator copies it into the README.

| Rule | Task | Proof |
|---|---|---|
| company AC1 | T3, T8, T19 | HTTP tests; UAT from an empty database |
| company AC7 | T3, T4, T19 | HTTP test: a Division in the new Company is saved, and its Company context is 404 for the Group admin; UAT |
| company AC2 to AC6 | T3, T13 | HTTP tests; component test of the field message |
| company AC8, AC9 | T10, T18 | HTTP test with a false image; the fake storage fails |
| company AC10 | T3 | HTTP test at the limit, and ten parallel adds |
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
| organization AB7 | T7 | HTTP test with and without the second right |
| organization AB8 | T7 | HTTP tests: a given Jabatan, a given Group role, and a right added to a held Jabatan |
| organization AB6 | T7 | HTTP test: no link, no end of sessions, no change |
| organization AB5 | T1, T5 | HTTP test and a raw SQL write |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract, then the people | `claude:opus` | `feature/group-company-setup-contract` for T1 and T2; `feature/group-company-setup-people` for T7 and T8 | the paths of T1, T2, T7, T8; `SetupState` in the module `organization` after `be-org` closed; in `platform/` only `permission`, `db`, `apierror`, `testkit` | the web apps, `packages/`, `docs/`; from the Contract SHA on, the module folders of the other tracks |
| be-company | `claude:opus` | `feature/group-company-setup-company` | `apps/api/internal/modules/company/` (T3, then T10 in a new session); the new package `pagination` in `apps/api/internal/platform/` | the other modules, `platform/`, `app/`, migrations |
| be-org | `claude:opus` | `feature/group-company-setup-org` | the folder of the module `organization` | the same |
| be-files | `claude:sonnet` | `feature/group-company-setup-files` | the paths of T9; in `apps/api/internal/modules/company/` only `module.go`, for the new dependency; the field `FileStorage` in `apps/api/cmd/api/main.go` and `apps/api/cmd/worker/main.go`; one new file in `apps/api/internal/platform/testkit/` | the other modules, the rest of `platform/`, migrations |
| ui | `claude:sonnet` | `feature/group-company-setup-ui` | `packages/ui/`, without `package.json`; the new `submit-state.ts` in `packages/web-core/src/` and its test | the apps, the other packages |
| fe-a | `claude:opus` | `feature/group-company-setup-fe-a` | `apps/hr-web/` without the feature `organization` and its routes; `packages/web-core/src/messages.ts`; in `packages/ui/` the form sheet, the form dialog, the discard dialog, and the variant of the submit button (after the `ui` track closed); `picture` of `search-choice.tsx`; `packages/web-core/src/tab-sync.ts`; the line 6e of `verify-greps.ts` | the other files of `packages/`, `apps/employee-web/`, `apps/api/` |
| fe-b | `claude:opus` | `feature/group-company-setup-fe-b` | the feature `organization` of `apps/hr-web` and its routes; in `packages/ui/` the server search of `search-choice.tsx` and `combobox-field.tsx` | every other path |
| docs | this session | `feature/group-company-setup`, after the tracks merge | the paths of T20, `apps/api/openapi.json` and the route tree at each merge, each `package.json` and `bun.lock`, the ledger, the review records | source code |

## Execution Context

- Execution mode: `1`, Full execution (user, 2026-12-31, with the design, the plan, ADR 0024 and 0025, the assumptions, and the copy)
- Session environment: `Env: local-dev · Harness: orca 1.4.328 · Session: claude:opus-5.6`
- Transport: `orca`; reviews by `cli`, read-only, as in the earlier jobs of this repo
- Orchestrator: this session, `claude:opus-5.6`
- Doc author: `claude:opus-5.6`
- Doc reviewer: `codex:gpt-6-luna`, effort medium (user)
- Main executor (contract): `claude:opus` (user)
- Parallel executors: `be-company`, `be-org`, the people tasks = `claude:opus` (user, "both API tracks"); `fe-a`, `fe-b` = `claude:opus` (user, the hr-web track);
  `be-files`, `ui` = `claude:sonnet` (user)
- Code reviewer: `codex:gpt-6-luna`, effort medium (user)
- Review cap: 5
- Finish: local merge after the `ya` of the user; no remote
- GitHub tracking: `no`, no remote
- UAT: runs, in the live Orca browser with `claude:haiku`, effort high
- Team mode: `solo`
- Positions: `SA=Owner; ARC=Owner; BE=Owner; FE=Owner; QA=Owner`
- QA report: docs/qa/2026-12-31-group-setup.md, written in T20
- Contract SHA: `02cebea` (keys, error codes), then `da8b48e` (operations of T3), then `bcac37b` (T4 to T6), `486e8cc` (T21), the logo operations of T10, and `6b48602` (people, setup summary)
- Fork SHA (track worktrees start here): `de18bf7` for `contract` and `ui`; `7e0058b` (the merge of the contract) for `be-company`, `be-org`, and `be-files`
- Base commit: `f14700c`
- Environment per track: `contract` uses `hris_core_group_setup`, Redis 8, API port 3210. `ui` needs no database and no port. The test Redis is 13 for `be-company`, 14 for
  `be-org`, 15 for `be-files`. Only the coordinator runs Go with `-race`, after a merge. MinIO runs on `127.0.0.1:9000` in an Orca terminal; its keys and data are in
  `~/.hris-minio`, outside the repo. The user approved the clean of the Go build cache: 16 GB of the disk were free at the start

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN | – | codex:gpt-6-luna | 6cda19f → r3 | read-only CLI | 0 | r1 to r3; the last medium finding rejected with evidence (`docs/reviews/2026-12-31-group-setup-design-r1.md`, `-r2.md`, `-r3.md`) |
| review-PLAN | – | codex:gpt-6-luna | ea4b3b3 | read-only CLI | 0 | r1 to r2 APPROVED (`docs/reviews/2026-12-31-group-setup-plan-r1.md`, `-r2.md`) |
| build | T1 | claude:opus (2.1.358) | de18bf7 → a0190b6 | T1 Verification, dispatch `ctx_e462e5354075` | 0 | RED: 5 sign-in cases 200 instead of 401; the coordinator read the migration and reran migrations, auth, organization, and db: green |
| build | T2 | claude:opus (2.1.358) | a0190b6 → 02cebea | T2 Verification, lint, `sqlc diff`, rules, `-race` | 0 | `/tmp/group-setup/report-contract.md` |
| build | T11 | claude:sonnet (2.1.358) | 8bd7dac → 39b58f6 | ui 122/122, web-core 159/159, lint, check, greps | 0 | the coordinator reran both test suites; with the submit button of the new DS-O04 |
| review-CODE | T11 | codex:gpt-6-luna | 39b58f6 | three slices | 0 | r1 REVISE: one finding accepted, two rejected with evidence (`docs/reviews/2026-12-31-group-setup-code-ui-r1.md`) |
| build | T3 | claude:opus (2.1.358) | 7e0058b → 29c2f54 | T3 Verification, lint, `sqlc diff`, rules | 0 | with the package `pagination` (4558714); the coordinator reran the module, `internal/app`, and `archtest` after the merge |
| security | T3 | claude:opus | 29c2f54 → 4356eb8 | backend-security-review | 0 | two low findings, both accepted |
| build | T4 | claude:opus (2.1.358) | 7e0058b → b0ed81f | T4 Verification | 0 | 36 tests |
| build | T9 | claude:sonnet (2.1.358) | 7e0058b → 1920602 | probe N3 on MinIO, T9 Verification, `govulncheck` | 0 | MinIO refuses a wrong size, type, an expired and an unsigned request |
| security | T9 | claude:sonnet | 1920602 → d43e711 | backend-security-review | 0 | F1 to F4 accepted |
| fix | T9 | claude:sonnet | d43e711 → c1d7c10 | tests, lint, rules, probe on MinIO | 0 | F1 to F4 fixed; MinIO refuses the second write of one key |
| build | T12, T13 | claude:opus | 1ef6157 → 0adf602 | 52 and 70 tests, lint, check, build, greps, bundle 268 of 300 KB | 0 | AC42 timed out under load; the coordinator reran it at the normal limit: green |
| security | T12, T13 | claude:opus | 0adf602 → 1761886 | frontend-security-review | 0 | W1 low, accepted |
| review-CODE | T12, T13 | codex:gpt-6-luna | 1761886 | five slices | 0 | r1: one finding accepted, three rejected with evidence (`docs/reviews/2026-12-31-group-setup-code-fe-a-r1.md`) |
| fix | T3 | claude:opus | b498ab3 → ca7a9ed | C1, C2, C-1, F1 | 0 | at most 100 Companies |
| build | T10 | claude:opus | ca7a9ed → 05a15d9 | T10 Verification, 18 broken guards | 0 | `/tmp/group-setup/report-company2.md` |
| security | T10 | claude:opus | 05a15d9 → a0151ad | backend-security-review | 0 | L4 medium, L1 to L3 low, all accepted |
| fix | T11, UI-2-1 | claude:sonnet | 39b58f6 → e913271 | ui 124/124, lint, check | 0 | Tooltip of the tree; the coordinator reran the tests |
| review-CODE | T3, T9 | codex:gpt-6-luna | 29c2f54, c1d7c10 | five slices | 0 | r1: two slices APPROVED, three REVISE; two code findings accepted, one doc finding fixed, one rejected (`docs/reviews/2026-12-31-group-setup-code-be-r1.md`) |
| build | T5 | claude:opus | b0ed81f → 2fe0f15 | T5 Verification | 0 | 65 tests |
| build | T6 | claude:opus | 2fe0f15 → a14957a | T6 Verification, lint, `sqlc diff`, rules | 0 | 75 tests, 24 of 25 removed guards made a test fail; the coordinator reran the module, `internal/app`, and `archtest` after the merge |
| security | T4 to T6 | claude:opus | a14957a → e6ff676 | backend-security-review | 0 | S1 accepted, fixed in T22; S2 decided: no reason for the delete of a Jabatan without a holder (BR18) |
| build | T21 | claude:opus | 7fbcbde → 050f135 | T21 Verification | 0 | the coordinator reran the session and contract tests after the merge |
| build | T22 | claude:opus | bcac37b → 0e3e172 | T22 Verification, lint, `sqlc diff`, rules | 0 | at most 17 576 Accounts by the username, so the id list is bounded |
| build | T14 | claude:opus | 804f5b2 → 6b4fc0c | T14 Verification | 0 | with the server search of the choice (76feebe) |
| build | T15 | claude:opus | 6b4fc0c → 7fc2af8 | T15 Verification | 0 | 172 tests |
| build | T16 | claude:opus | 7fc2af8 → d918f18 | T16 Verification, lint, check, build, greps | 0 | 191 tests, 17 broken guards; bundle 283 of 300 KB |
| security | T14 to T16 | claude:opus | d918f18 → 9106cb9 | frontend-security-review | 0 | S1 and S2 low, both accepted: S2 by FF08 |
| build | T7 | claude:opus | a10eeda → 9f7eaaa | T7 Verification, lint, `sqlc diff`, rules, 18 broken guards | 0 | `/tmp/group-setup/report-people.md` |
| build | T8 | claude:opus | d5d5b97 → 8f7dbbb | T8 Verification, app, archtest, db, organization, 5 broken guards | 0 | the coordinator reran the contract and takeover tests after the merge |
| security | T7, T8, T21 | claude:opus | 9f7eaaa | backend-security-review | 0 | P1 accepted, P2 decided by the owner: the link needs two rights, P3 and P4 accepted risks |
| fix | W2, D3, D6, logo in the switcher | claude:opus | ab30c37 → a539299 | env, start, company, layout tests | 0 | 11 tests red first |
| build | T17 | claude:opus | a539299 → 5baaca9 | T17 Verification, lint, check, build, greps | 0 | 136 tests, 10 broken guards |
| build | T19 | claude:opus | aac8743 → ec305e2 | T19 Verification, all of hr-web 821, bundle | 0 | 295 of 300 KB |
| security | T17, T19 | claude:opus | 5baaca9 → 9c8a26e | frontend-security-review | 0 | W3 low, accepted risk |
| fix | T10 | claude:opus | a10eeda → 8eb32eb | L1 to L4, T10 Verification, lint, rules | 0 | the worst accepted file takes 2.6 s instead of 37 s |
| fix | T21 mapping, W1, F2 | claude:opus | a10eeda → 7baf05b | session, layout, company, ui tests | 0 | 7 broken guards |
| build | T18 | claude:opus | 7baf05b → 59bf01a | T18 Verification 211, all of hr-web 608, ui 145, web-core 160, lint, check, build, greps | 0 | bundle 286 of 300 KB; no browser yet |
| security | T18 | claude:opus | 59bf01a | frontend-security-review | 0 | W2 low, accepted, fixed with T17 |
| review-CODE | T4 to T6 | codex:gpt-6-luna | 214720f | six slices | 0 | r1: three APPROVED, three REVISE by one finding, rejected with evidence (`docs/reviews/2026-12-31-group-setup-code-org-r1.md`) |
| review-CODE | T14 to T16 | codex:gpt-6-luna | a10eeda | five slices | 0 | r1: four APPROVED, one REVISE by S2, accepted (`docs/reviews/2026-12-31-group-setup-code-fe-b-r1.md`) |
| fix | T14 to T16 | claude:opus | ad6163b → 9b9fb31 | S1, S2, 3-F1, DS-N06; 230 and 144 tests | 0 | 30 changed guards fail |
| visual | T12 to T16 | claude:haiku, effort high | ad6163b | live Orca browser, 1280 and 1440 px | 0 | ten of eleven cases pass, five small findings accepted (`docs/reviews/2026-12-31-group-setup-visual-r1.md`) |
| review-CODE | T10, fixes of T3 and T14 to T16 | codex:gpt-6-luna | b82d8dc | three slices | 0 | one APPROVED, two REVISE; one finding accepted, one rejected until the browser proof (`docs/reviews/2026-12-31-group-setup-code-logo-r1.md`) |
| fix | T14 to T16 | claude:opus | 0f7521d → b1f358d | D5, D8, 3-F1; 363, 161, and 147 tests, lint, check, greps | 0 | the focus after "Batal" needs the browser |
| review-CODE | T7, T8, T21 | codex:gpt-6-luna | 8925ea2 | four slices | 0 | r1: two APPROVED, two REVISE; P1 accepted, one rejected with evidence (`docs/reviews/2026-12-31-group-setup-code-people-r1.md`) |
| fix | T7 | claude:opus | 068e911 → 3a21a78 | P1, P2, the matrix; the whole module auth, lint, `sqlc diff`, rules, 6 broken guards | 0 | P5 medium is new |
| fix | T7 | claude:opus | 1846078 → ba1c36a | P5, the modules auth, migrations, cmd, lint, `sqlc diff`, rules, 12 broken guards | 0 | a link that was redeemed before the give stays possible: the rule covers an unused link |
| review-CODE | T17, T18, T19 | codex:gpt-6-luna | b51e7b4 | five slices | 0 | four APPROVED, one REVISE by one finding, accepted (`docs/reviews/2026-12-31-group-setup-code-fe-a-r2.md`) |
| fix | T17 | claude:opus | 12a2eb0 → 7a9b2f2 | 4-F1, the empty line of a list, two texts; web-core 165, hr-web 204, lint, check, build, greps | 0 | 296 of 300 KB; the text of an ended link gets softer with the UAT fixes |
| review-CODE | P5 of T7 | codex:gpt-6-luna | 19b23bf | one slice | 0 | REVISE by one finding, rejected with evidence (`docs/reviews/2026-12-31-group-setup-code-people-r2.md`) |
| docs | T20 | this session | a358628 | refs, workflow, skills, lessons, 251 script tests | 0 | the QA report and the UAT report follow |
| UAT 7a | all | claude:haiku, effort high | 19b23bf | live Orca browser, `hris_core_dev_uat_group_setup`, API 3220, web 3221 and 3222 | 0 | 17 of 19 pass, two rejected as defects, one observation accepted (`docs/uat/2027-01-01-group-setup.md`) |
| fix | T17, T18 | claude:opus | d974aad → 4c6dc4b | initials without the legal form, text of an ended link; 382 tests, lint, check, greps | 0 | "PT Pertamina (Persero)" still gives a bracket: known, low |
| review-CODE | branch | codex:gpt-6-luna | 95179a3 | four slices over the seams | 0 | r1: three APPROVED; two doc findings, one fixed, one rejected (`docs/reviews/2026-12-31-group-setup-code-branch-r1.md`) |
| UAT 7b | all | claude:haiku, effort high | 19b23bf | exploratory run, `/tmp/group-setup` environment | 0 | no access opened; X0 and X2 accepted, X1 and X3 rejected; Group mode not reached (`docs/uat/2027-01-01-group-setup.md`) |
| fix | UAT 7b X0 | claude:opus | 2399788 → 0f278a3 | Group mode first in a new browser (BR34, AC60, owner 2027-01-01); RED 3, GREEN | 0 | 1175 web tests, lint, checks, greps |
| fix | UAT 7b X2 | claude:opus | 0f278a3 → bf37f34 | arrow keys open a searchable choice in a form; RED 2, GREEN 29 | 0 | the same run |
| gate | backend | claude:opus-5.6 | d86ac32 | `go test -race ./...` 22 packages, golangci-lint, fmt, `sqlc diff`, `govulncheck`, openapi without a diff | 0 | the tests ran on 2399788 with the same tree `apps/api` d206987 |
| gate | frontend | claude:opus-5.6 | d86ac32 | `lint:web`, type checks, build, greps, bundle, `bun audit`; tests: hr-web 857, employee-web 218, web-core 168, ui 150 | 0 | in the parallel run two hr-web tests passed the 5 second limit (known Q2 of the sign-in QA); alone at the normal limit all pass |
| review-CODE | branch r2 | codex:gpt-6-luna | 95179a3..d86ac32 | the late fixes | 0 | APPROVED, no finding |
| UAT retest | Group mode | claude:haiku, effort high | d86ac32 | 12 cases, `hris_core_dev_uat_retest` | 0 | 10 pass, 2 not reached (AC19, AB7: HTTP tests); four findings rejected |
| fix | QA Q1, Q2 | claude:opus | 03e3aed → 6aef600 | initials from letters and digits; the server of the app loads before the first route test; RED 13 and a timeout, GREEN | 0 | three rounds of both web test suites at once, load up to 43 |
| fix | QA Q3 | claude:opus | 03e3aed → 11236b7 | skeletons in own files, later parts, toasts; largest page 296 → 285 KB | 0 | goal 270 KB met by 15 of 20 pages; the rest holds its form at the start |
| gate | frontend | claude:opus-5.6 | 2ac1642 | lint, type checks, build, greps, bundle; tests: hr-web 881, employee-web 218, web-core 168, ui 152 | 0 | one parallel run at the normal limit |
| review-CODE | branch r3 | codex:gpt-6-luna | 03e3aed..2ac1642 | the fixes of the QA findings | 0 | one medium lowered to an accepted risk, one low rejected |

No separate smoke test ran: `transports.md` §4 has no row yet. The first report of each worker (commit, tools, `worker_done`) is the probe, before any
further launch of that model.

## Record

UAT: `docs/uat/2027-01-01-group-setup.md` and `docs/uat/2027-01-01-screen-look.md`, sign-off Owner, 2027-01-01

The look of the screens follows `docs/plans/2027-01-01-screen-look.md`, on the same branch.
