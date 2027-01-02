# Plan: CSV import of work locations

Date: 2027-01-02 · Branch: `feature/work-location` (flow §2.0), beside [the plan of the module](2027-01-02-work-location.md) · Tier: Full
Modules: [location](../modules/location/README.md) · Apps: `hr-web`

## Change brief

HR adds and changes many Locations from one CSV file. The Company mode and the Group mode each have their own template. The upload checks every row, the
person looks at the result, and the worker writes the rows. It is the first import, so it builds the two platform packages that the employee import
uses later.

- Rules and examples: [README](../modules/location/README.md), BR20 to BR28 and BR31, AC21 to AC28 and AC32, AB7 to AB11.
- Design: the part Import of [ui.md](../modules/location/ui.md), [api.md](../modules/location/api.md), [data.md](../modules/location/data.md), and
  [flow.md](../modules/location/flow.md). Decision: [ADR 0030](../architecture/0030-csv-imports.md).
- The user wants it in the same merge as the module (2027-01-02).
- Non-goals: an export of Locations, XLSX files, a delete or a status change from a file, chunks for more than 500 rows, a list of old imports.
- The start bundle confirmed the former ASSUMPTION rows: the limits of BR27, the periods of BR28, and the postal code of a file, which must belong to its district.

Findings, each checked 2027-01-02:

- 11 580 pairs of postal code and district name exist in the region data. Each names one district, also after spaces and signs are removed.
- `internal/platform/report/csv.go` writes and escapes CSV already. `csvfile` reads only, and takes the escape rule from there (DRY).
- The queue `heavy` and the worker exist (`internal/platform/jobs/jobs.go`). `filestore` is the example of a platform package with a table and a clean-up.
- `db.InCompanies` has a closed list of four callers (`internal/platform/db/callers_test.go`). This plan adds none.
- The server entry of the web app and the API limit the body of a request. The upload needs its own limit in both.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T9 | docs | skill, first task | `.agents/skills/import-pipeline/` | – | – | `bun run check:skills`, `bun run check:refs`; no line of the skill still writes a part of a file by default | – |
| T1 | csv | platform | `apps/api/internal/platform/csvfile/`, `apps/api/internal/platform/report/` | `import-pipeline`, `backend-testing` | A03, S18, S19, T13 | `go -C apps/api test ./internal/platform/csvfile/... ./internal/platform/report/...` (fails first), with a fuzz test | T9 |
| T2 | contract | migration, platform | `apps/api/migrations/`, `apps/api/internal/platform/imports/`, `apps/api/sqlc.yaml` | `backend-database`, `backend-jobs`, `backend-testing` | D01, D02, D11, D12, D13, D16, J10, J11 | tests of `migrations` and `imports` (fail first); up, down, up on the track database | T9 |
| T3 | contract | keys, upload, template, columns, status, wrong rows | `apps/api/internal/modules/location/`, `apps/api/internal/platform/permission/`, `apps/api/internal/app/`, `apps/api/internal/platform/httpserver/` | `import-pipeline`, `backend-endpoint`, `rbac`, `file-upload`, `backend-testing` | A04, D04, D05, D09, H01, H08, S01, S02, S09, S15, S19, S27, G16 | tests of `location`, `permission`, `app`, and `httpserver` (fail first); the statement count is equal for 20 and 500 rows | T1, T2 |
| T4 | contract | start, worker, schedules | `apps/api/internal/modules/location/`, `apps/api/internal/platform/imports/`, `apps/api/internal/modules/organization/`, `apps/api/internal/modules/auth/`, `apps/api/internal/app/` | `import-pipeline`, `backend-jobs`, `backend-testing` | A02, A03, D12, D13, D14, J01, J02, J03, J04, J05, J06, J07, J11, J12, S02, S28 | tests of `location`, `imports`, `organization`, `auth`, and `app` (fail first), with the races of N4 | T3 |
| T5 | contract | contract | `apps/api/openapi.json` | `frontend-api-client` | H01, H06 | `bun turbo run openapi --filter=@hris/api`; `bun turbo run check --filter=...@hris/api`; only additions | T4 |
| T10 | lock | contract lock: keys, DTO, routes, handlers that check the key and then answer 503 | `apps/api/internal/modules/location/`, `apps/api/internal/platform/permission/`, `apps/api/openapi.json` | `backend-endpoint`, `rbac`, `frontend-api-client`, `backend-testing` | A04, H01, H06, H08, S01, S27 | tests of 401 and 403 per operation (fail first); `bun turbo run openapi --filter=@hris/api`, only additions | T9 |
| T11 | fe | parts without the contract: drop zone, body limits of the server | `packages/ui/src/components/`, `packages/web-core/src/`, `apps/hr-web/server.ts`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts` | `frontend-ui`, `file-upload`, `frontend-testing` | FU01, FU05, FS12, S06 | tests of `ui`, `web-core`, and `start` (fail first); `visual: drop zone` | T9 |
| T6 | fe | server functions, queries | `apps/hr-web/src/features/location/import/`, `apps/hr-web/src/server/`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/server.ts`, `packages/web-core/src/` | `frontend-api-client`, `file-upload`, `frontend-testing` | FA02, FA06, FA10, FS01, FS12, FD03, FD10, FS11 | tests of the folder, of `server`, and of `web-core` (fail first); type check of both apps | T5 |
| T7 | fe | wizard, routes, list button | `apps/hr-web/src/features/location/`, `apps/hr-web/src/app/(app)/group/locations/`, `apps/hr-web/src/app/(app)/c/$companyId/locations/`, `packages/ui/src/components/` | `frontend-design`, `frontend-ui`, `frontend-route`, `live-updates`, `frontend-testing`, `rbac` | FA01, FT05, FD10, FU01, FU05, FS12 | tests of the feature and of `ui` (fail first); `visual: each step, both modes, a failed Company` | T6 |
| T8 | docs | docs | `docs/modules/location/`, `docs/architecture/`, `docs/prd/README.md`, `AGENTS.md`, `.agents/skills/import-pipeline/`, `.agents/skills/backend-jobs/`, `.agents/skills/file-upload/`, `scripts/planned-paths.json` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`; status `implemented` | T7 |
| T12 | contract | contract, backend: all rows of a preview | `apps/api/internal/modules/location/`, `apps/api/openapi.json` | `backend-endpoint`, `backend-testing`, `rbac`, `backend-security-review` | A04, D09, H01, H06, H08, S01, S03, S09, G16 | tests of `location` and `app` (fail first): 401, 403, and 404 of the other Company and the other mode; `backend-verify.ts --skip test,web`; `openapi`, only additions | T8 |
| T13 | fe | table "Isi Berkas" in Periksa | `apps/hr-web/src/features/location/import/` | `frontend-api-client`, `frontend-ui`, `frontend-testing`, `frontend-security-review` | FA02, FD02, FD03, FS01, FT05, FU01 | tests of the folder (fail first); type check, lint, greps; `visual: both modes at 1440 and 390` | T12 |
| T14 | docs | docs | `docs/modules/location/`, `.agents/skills/import-pipeline/` | `module-documentation` | – | `bun run check:refs`, `bun run check:skills`; status `implemented` | T13 |

Notes:

- N1, split of the work (T3, T4): the module has its own files for the import, named `service_import_<topic>.go`, because `archtest` lets only such a layer name use `store`. Each file stays below 500 lines.
  Each backend task also runs `bun .agents/skills/backend-verify/scripts/backend-verify.ts --skip test,web`. Its rule scan fails on a longer source file (G16).
- N2, the check reads in batches: the Companies of the file, the regions by postal code, the stored codes and names of each Company, and the count of its Locations.
  The same function checks at the upload and in the worker, so both have one answer.
- N3, the write is one `INSERT … SELECT FROM unnest` and one `UPDATE … FROM unnest` per run. An update raises the version of a row only when a value changes, so an open
  form sees it (D12). An equal row counts as `unchanged`.
- N4, races (T07, T08): two parallel starts; the job twice at once; a start against the clean-up; an import against an add with the same code; an import at 499 Locations;
  a change of a Location between the preview and the job; two Companies of one batch at once, one of them busy.
- N5, the right of the starter: `organization` has the keys of an Account (`KeysInCompany`, `GroupRights`). `auth` gets one package function `AccountActive(ctx, tx, accountID)`. `internal/app` passes
  it into the `Deps` of `location`, as it passes `auth.HolderNames` into `organization`. So `location` never imports `auth` (A06).
- N6, the upload in `hr-web`: a POST server function with `FormData`. The limit of the server entry holds for the whole server, and it is 64 KB today. So `hr-web` gets its own entry with 1 MB and 16 KB for the frame of the form. The first request
  middleware of `start.ts` then refuses with 413 each other request above 64 KB, and each one with a body but no `Content-Length`. It compares the path with the address of the upload function. `employee-web`
  keeps the shared entry. On the built server a file of 1 MB passes, 1 MB and one byte is 413, and 65 KB to another function is 413. The server function passes the bytes and reads no row.
- N10, all or nothing (user, 2027-01-02): one function says whether a file may start for a choice. The preview, the start, and the worker use it. The skill `import-pipeline` still
  says that the right rows go in. The plan gate closes `.agents/` until the approval, so T9 corrects it right after the approval and before each other task: all or nothing becomes the
  default, and a module that wants less asks the user. The tracks start from the commit of T9. T8 later adds what the build taught.
- N7, the drop zone is new in `packages/ui`, because the employee import needs it too. It works with the keyboard.
- N8, the two tracks of `contract` and `csv` start at once, after T9. `fe` starts from the Contract SHA.
- N11, backend and frontend at one time (user, 2027-01-02): T10 locks the contract first, on its own branch. T2, T1, T10, and T11 start together. T10 merges into `contract` and into `fe`; its commit is the
  Contract SHA. T3 and T4 then replace the 503 handlers while `fe` builds T6 and T7 against the locked contract. T5 proves that `openapi.json` did not change after the lock. A change of the contract stops `fe` until the orchestrator
  merges the new one. All of it stays in the one PR of the module.
- N12, warning (found by T10): the design named a warning for an unknown column and gave it no field. `ignored_columns` now carries it. T10 also adds the codes to `internal/platform/apierror` and their texts to
  `packages/web-core/src/messages.ts`.
- N13, the table of all rows (user, 2027-01-02): the check showed a line number, a column, and a reason, so HR had to open the file to find the Location. The user approved a table of all rows with their cells,
  before the merge. One wrong row still locks the whole file (BR25). The rows are stored already; the stored JSON gets one optional field, so there is no migration. One session of `claude:sonnet` builds T12 and T13 in the
  worktree of `contract`, one commit per task. The result of a failed run keeps its short table.
- N9, the track of the module pages (`feature/work-location-fe`) merges into the plan branch before T7.

## Proof of each rule

| Rule | Test | Task |
|---|---|---|
| BR20, BR25, AC21 | HTTP: counts, the download with all rows, a direct start is 409 and makes no job; component: the button is locked, and a warning does not lock it; job: all 10 stored | T3, T4, T7 |
| BR25, BR26, AC33 | HTTP: every row with its cells and all reasons, in both modes; component: status, tint, and tabs follow the choice | T12, T13 |
| BR31, AC32 | job: a name taken after the preview; nothing stored, no second try, another Company done | T4 |
| BR21, AC22 | HTTP: each template in the other mode; the template with one filled row passes | T3 |
| BR20, AC23, AB8 | HTTP and job: two Companies, an unknown and an inactive code with one reason | T3, T4 |
| BR22, AC24 | HTTP: spaces, capitals, "Kec.", a wrong pair, a village, a double village | T3 |
| BR23, BR24, AC25 | job: skip, update, empty cells, another district | T4 |
| BR26, AC26 | HTTP and job: an inactive row with "skip" and with "update"; component: the choice locks and opens the button | T3, T4 |
| BR27, AC27 | HTTP: 500 and 501 rows in both modes, 1 MB, 498 stored | T3 |
| BR28, AC28 | job: ages around both limits | T4 |
| AB7 | HTTP: each route with the id of PT B, in both modes: 404 | T3, T4 |
| AB9 | N4 | T4 |
| AB10 | job: the key is gone, the Account is closed while it keeps its key | T4 |
| S06 | the built server: the three sizes of N6 | T6 |
| AB11 | `csvfile`: zip, image, NUL, long line, broken quote; HTTP: a formula in the download | T1, T3 |
| 401, 403, audit | each operation in both modes; one entry for the start and one for the end | T3, T4 |
| Steps, states, polling | component: a reload in each step, one start on a double click, the end of the polling, no right | T7 |
| Files of Excel and Google Sheets | UAT | – |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| csv | claude:sonnet | `feature/work-location-import-csv` | `apps/api/internal/platform/csvfile/`, `apps/api/internal/platform/report/` | every other path |
| contract | claude:sonnet | `feature/work-location-import` | `apps/api/` without the two folders of `csv` | `apps/hr-web/`, `packages/` |
| fe | claude:sonnet | `feature/work-location-import-fe` | `apps/hr-web/src/features/location/`, `apps/hr-web/src/server/`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/server.ts`, the two route folders `locations/`, `routeTree.gen.ts`, `packages/web-core/src/`, `packages/ui/src/components/` | `apps/api/` |
| lock (T10) | claude:sonnet | `feature/work-location-import-lock` | `apps/api/internal/modules/location/`, `apps/api/internal/platform/permission/`, `apps/api/internal/platform/apierror/`, `apps/api/internal/app/`, `apps/api/openapi.json`, `packages/web-core/src/messages.ts` with its test | every other path |
| docs | orchestrator | `feature/work-location` | `docs/`, `AGENTS.md`, `.agents/`, `scripts/planned-paths.json` | `apps/`, `packages/` |

## Execution Context

- Execution mode: 1 (full execution). Design and plan approved by the user on 2027-01-02, with one limit of 500 rows for both modes
- Session environment: Env: local-dev · Harness: orca 1.4.329 · Session: claude:opus-5-6
- Transport: orca · Orchestrator and doc author: claude:opus-5-6 (this session) · Doc reviewer: codex:gpt-6-luna medium
- Main executor (contract): claude:sonnet
- Parallel executors: csv = claude:sonnet, fe (hr-web) = claude:sonnet
- Code reviewer: codex:gpt-6-luna medium · Review cap: 5
- Finish: with the module: push, draft PR, and CI check; the merge into `dev` waits for the user
- GitHub tracking: yes, in milestone #1
- UAT: runs, together with the UAT of the module
- Team mode: solo
- Environment per track: contract uses the database `hris_core_work_location_import` and Redis index 10; csv runs tests only; fe uses the ports 3230 and 3231
- Contract SHA: `de791dc` (T10) · Fork SHA: `de791dc` · Base commit: `bd96874` (start of `csv` and `contract`, 2027-01-02)

## GitHub

- Milestone: #1
- Issues: contract #11, csv #12, fe #13, docs #14
- Branch cleanup: auto-delete (repo default)

## Ledger

Format and writer: `docs/ai-development-flow.md` §7.

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN, review-PLAN | – | codex:gpt-6-luna | 177b492 → f7243d2 | worker-start, Orca | r1–r4 APPROVED f7243d2 | `docs/reviews/2027-01-02-location-import-{design,plan}-r1.md`, `docs/reviews/2027-01-02-work-location-designplan-r8.md`, `docs/reviews/2027-01-02-location-import-designplan-r{3..4}.md` |
| task | T9 | claude:opus-5-6 | f7243d2 → a066736 | `bun run check:skills`, `bun run check:refs` | 0 | the skill makes all or nothing the default |
| task | T1 | claude:sonnet | bd96874 → ecd75af | worker-start, Orca; `go test -race` of csvfile, report, archtest; `backend-verify.ts --skip test,web` | 0 | RED by behavior; rerun by the orchestrator; the bytes of the existing exports are equal |
| security | T1 | claude:sonnet | bd96874 → ecd75af | the building session; the orchestrator read the code | 0 | six notes, no must-fix: `docs/reviews/2027-01-02-location-import-t1-security.md` |
| review-CODE | csv | codex:gpt-6-luna | bd96874 → f55b34b | worker-start, Orca; one fix by claude:sonnet | r1–r2 APPROVED f55b34b | `docs/reviews/2027-01-02-location-import-code-csv.md` |
| merge | csv | claude:opus-5-6 | f55b34b → 17de696 | `git merge --no-ff` | 0 | both folders equal the reviewed commit |
| task | T10 | claude:sonnet | 465084c → de791dc | worker-start, Orca; `go test -race` of location, permission, apierror, app, archtest; `backend-verify.ts --skip test,web`; `openapi` | 0 | RED by behavior; rerun by the orchestrator; a comparison of both files shows only additions; the security gate and the CODE review come with the track `contract` |
| task | T11 | claude:sonnet | 6c3742c → 0215967 | worker-start, Orca; lint, type check, tests, build of both apps, greps, bundle; the built server | 0 | RED by behavior; `start` and `server` tests and the type check rerun by the orchestrator after the merge of the contract; `visual:` drop zone at 1440 and 390 |
| merge | plan branch and T10 into fe | claude:opus-5-6 | 0215967 → 473e517 | `git merge --no-ff` | 0 | no conflict |
| task | T2 | claude:sonnet | bd96874 → f85988c | worker-start, Orca; `go test -race` of migrations, imports, archtest, app; `backend-verify.ts --skip test,web`; up, down, up | 0 | RED by behavior; rerun by the orchestrator, who also read the package |
| merge | plan branch and T10 into contract | claude:opus-5-6 | f85988c → 2b04515 | `git merge --no-ff`; `go vet`; tests of location, imports, csvfile, app, archtest, migrations | 0 | no conflict |
| task | T3 | claude:sonnet | 2b04515 → c62be0c | worker-start, Orca; `go test -race` of location, platform, app, archtest; `backend-verify.ts --skip test,web`; `openapi` | 0 | RED by behavior; rerun by the orchestrator, who also read the code; the statement count is equal for 20 and 495 rows, proved by a mutant; `openapi.json` equals de791dc |
| task | T6 | claude:sonnet | 473e517 → 22e5d10 | worker-start, Orca; type check, lint, tests of all packages and web apps | 0 | RED by behavior |
| task | T7 | claude:sonnet | 22e5d10 → fb6f3a6 | worker-start, Orca, two sessions; type check, lint, tests, build, greps, bundle | 0 | RED by behavior; lint, greps, type check, and tests rerun by the orchestrator, who read the code; `visual:` each step, both modes, a failed Company at 1440 and 390, with a stub of the API |
| security | T6, T7, T11 | claude:sonnet | 255fc6c → fb6f3a6 | the building session | 0 | one low finding fixed: `docs/reviews/2027-01-02-location-import-fe-security.md` |
| review-CODE | fe import | codex:gpt-6-luna | 255fc6c → fb6f3a6 | worker-start, Orca, two slices | r1 APPROVED fb6f3a6 | `docs/reviews/2027-01-02-location-import-code-fe.md`; the merge waits for the track `contract`, because the branch holds T10 |
| task | T4 | claude:sonnet | c62be0c → 514f42e | worker-start, Orca; `go test -race` of location, platform, app, archtest, auth, organization; races ×5; `backend-verify.ts --skip test,web` | 0 | RED by behavior; the row lock proved by a mutant; the orchestrator read the code; one correction follows: `started_by` |
| task | T5 | claude:sonnet | 514f42e | `turbo openapi`, `turbo check` | 0 | `openapi.json` equals de791dc; the web apps are checked after the merge of both tracks |
| task | T4, correction | claude:sonnet | 514f42e → 4ef7b5e | worker-start, Orca; `go test -race` of migrations, imports, app, archtest, location; `backend-verify.ts --skip test,web`; down and up | 0 | the run keeps its starter in `started_by`; all rerun by the orchestrator |
| security | T2, T3, T4, T10 | claude:sonnet | 110f6d9 → cceee9a | worker-start, Orca, a fresh session; the fixes by another session | 0 | F1 must fix and F2 should fix, both fixed test-first; N2 and N5 fixed; N1, N3, N4 accepted; record on the track: location-import-contract-security |
| task | fixes of the gate | claude:sonnet | 2b98aa1 → cceee9a | `go test -race` of migrations, platform, app, archtest, location, company; `backend-verify.ts --skip test,web` | 0 | rerun by the orchestrator, who read the code; `openapi.json` equals de791dc; lesson L012 |
| review-CODE | contract | codex:gpt-6-luna | bf08429 → 2e21aa7 | worker-start, Orca, three slices and one delta; one fix by claude:sonnet | r1–r2 APPROVED 2e21aa7 | `docs/reviews/2027-01-02-location-import-code-contract.md` |
| merge | contract, fe | claude:opus-5-6 | 2e21aa7, fb6f3a6 → c61cd84 | `git merge --no-ff` | 0 | no conflict; each app folder equals the reviewed commit |
| task | T8 | claude:opus-5-6 | c61cd84 → 1e0bd4c | `check:refs`, `check:workflow`, `check:skills`, `check:lessons`; 295 script tests | 0 | statuses `implemented`; the skills describe the built packages |
| uat-7a | contract, fe | claude:haiku, effort high | 251403f | four testers in the live Orca browser | – | 52 cases; findings U1 (medium), U2, U3 (low); `docs/uat/2027-01-02-work-location.md` |
| task | fixes of U1 to U3 | claude:sonnet | 7f6bedb → c82daf5 | worker-start, Orca; `go test -race` of location, `backend-verify.ts --skip test,web`, lint, 622 and 245 web tests | 0 | rerun by the orchestrator, who read the code |
| review-CODE | fixes of U1 to U3 | codex:gpt-6-luna | 7f6bedb → c82daf5 | worker-start, Orca, one delta | r1 APPROVED c82daf5 | no finding; merged as 49ee66b |
| uat-7b | contract, fe | claude:haiku, effort high | 49ee66b | a new subagent in the live Orca browser, no diff | – | six findings, no defect; `docs/uat/2027-01-02-work-location.md` |
| gate | whole branch | claude:opus-5-6 | 49ee66b | `go test -race ./...`, lint, fmt, sqlc, govulncheck, openapi, rule scan; lint, type check, 2,321 web tests, build, greps, bundle, audit; docs checks | 0 | `check:plan-gate` exits 1 for three commits: see Record |
| task | X6, the box names the region | claude:sonnet | d62a199 → 5c189fe | worker-start, Orca; lint, type check, 246 `ui` and 626 `location` tests, greps | 0 | RED by behavior; the orchestrator read the code |
| task | exceptions of the plan gate, L013 | claude:opus-5-6 | 135406d | `bun test scripts`; `check:plan-gate`; docs checks | 0 | test first; chosen by the user |
| review-CODE | final delta of the branch | codex:gpt-6-luna | c82daf5 → 22e5df7 | worker-start, Orca | r1 APPROVED 22e5df7 | no finding; T12 to T14 follow |

## Record

UAT: passed, `docs/uat/2027-01-02-work-location.md`
UAT sign-off: UAT ok (user, 2027-01-02), for the state before T12 and T13
Change approved: T12 to T14, the table of all rows in Periksa, before the merge (user, 2027-01-02, two answers in the question tool)
Plan gate: 76cafad, 08db754, and a066736 came after the consent of the user, but not after its record in a plan. The user chose an exception for each (2027-01-02); lesson L013.
