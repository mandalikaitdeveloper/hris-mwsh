# Plan: work locations

Date: 2027-01-02 · Branch: `feature/work-location` (flow §2.0) · Tier: Full
Modules: [location](../modules/location/README.md) · Apps: `hr-web`

## Change brief

Each Company gets a list of its work locations, in the Company mode and the Group mode of `hr-web`. A Location has a code, a name, a kind, an address, an
district with an optional village and postal code, an optional phone number, an optional point with a radius, and a time zone. The zone comes from the
province of the district, and HR can correct it. The employee module and attendance use the list later.

- Rules and examples: [README](../modules/location/README.md), BR1 to BR19, AC1 to AC20, AB1 to AB6. Ready: 2027-01-02, user.
- Screens, operations, tables, flows: [ui.md](../modules/location/ui.md), [api.md](../modules/location/api.md),
  [data.md](../modules/location/data.md), [flow.md](../modules/location/flow.md). Map and search: [ADR 0029](../architecture/0029-map-and-address-search.md).
- Change after T1 to T3 (user, 2027-01-02): the zone from the province, a phone number, "Outlet", and the infinite list. It adds T15 and T16 and changes
  T4, T5, T12, and T13. `geozone` stays for BR9 only.
- Second change of the same day (user): the region down to the district, the village and the postal code optional, one search box. It adds T17 and T18. T7 runs
  again after them.
- Non-goals: the assignment of an Employee to a Location, attendance, schedules, an own map server, CSV and print of the list.
- ASSUMPTION rows that the start bundle shows: the address is required and the name is unique; a point outside Indonesia is refused; a deactivation
  needs no reason; at most 500 Locations per Company; the Group mode shows one Company at a time; a change of a point never changes an old record;
  a newer province has the zone of its origin; the list has no CSV and no print; another region fills the zone and the postal code again; the postal code is optional.

Findings for the plan, each checked 2027-01-02:

- `tzf` v2.3.1 in a scratch program: Jakarta and Banyuwangi give `Asia/Jakarta`; Denpasar, Gilimanuk, and Atambua `Asia/Makassar`; Jayapura
  `Asia/Jayapura`; Pontianak and Palangkaraya `Asia/Pontianak`; Singapore and Dili a zone outside the list. The start took 64 ms.
- `maplibre-gl` 6.23.1 has the licence BSD-3-Clause.
- `GET /hr/group/setup` has its code in `apps/api/internal/modules/auth/service_setup.go:16`. Its handwritten fixtures are
  `apps/hr-web/test/mock-api.ts:117`, `company.functions.test.ts:197`, and `group-start.test.tsx:16`.
- `InCompanies` has a closed list of callers (`apps/api/internal/platform/db/callers_test.go`). The setup summary is in it, and no new caller comes.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | be-geo | platform | `apps/api/internal/platform/geozone/`, `apps/api/go.mod`, `apps/api/go.sum` | `backend-testing` | A03, C01, D18 | `go -C apps/api test ./internal/platform/geozone/...` (fails first); `govulncheck` | – |
| T2 | be-geo | platform | `apps/api/internal/platform/geocode/` | `backend-testing` | C02, C04, C07, S03, S15, S21, S23 | `go -C apps/api test ./internal/platform/geocode/...` (fails first) | – |
| T3 | contract | migration | `apps/api/migrations/`, one new file for `locations`, and its tests there | `backend-database` | D01, D02, D11, D13, D16 | up, down, up on the track database; `go -C apps/api test ./migrations/...` | – |
| T15 | contract | migration | `apps/api/migrations/`: the migration of T3 and its tests, `schema_test.go` | `backend-database` | D01, D02, D07, D13, D16, D17 | as T3: the tests fail first, then up, down, up on the track database; `go -C apps/api test ./migrations/...` | T3 |
| T4 | contract | module, operations | `apps/api/internal/modules/location/`, `apps/api/internal/platform/permission/`, `apps/api/internal/modules/company/`, `apps/api/internal/app/`, `apps/api/sqlc.yaml` | `backend-module`, `backend-auth`, `rbac`, `backend-testing` | A01, A04, E03, D10, D12, D14, H01, H08, S01, S02, S09, S14, S27 | tests of `location`, `permission`, `company`, and `app` (fail first) | T1, T15 |
| T5 | contract | operation places (and `/provinces`, which T18 replaces) | `apps/api/internal/modules/location/`, `apps/api/internal/app/`, `apps/api/.env.example` | `backend-endpoint`, `backend-testing` | C04, D03, H01, S01, S04, S15, S21 | tests of `location` and `app` (fail first) | T2, T4 |
| T6 | contract | setup summary | `apps/api/internal/modules/auth/`, `apps/api/internal/modules/location/`, `apps/api/internal/app/` | `backend-endpoint`, `backend-testing` | A02, A03, D09, H06 | `go -C apps/api test ./internal/modules/auth/... ./internal/archtest/...` (fails first) | T4 |
| T17 | contract | migration, region data | `apps/api/migrations/`, `apps/api/cmd/migrate/`, `apps/api/internal/platform/testkit/` | `backend-database`, `backend-testing` | D01, D02, D07, D13, D15, S23 | the tests fail first; up, down, up on the track database; `go -C apps/api test ./migrations/... ./cmd/migrate/... ./internal/platform/testkit/...`; the time of the package tests before and after | T15 |
| T18 | contract | operation regions, fields of the region | `apps/api/internal/modules/location/`, `apps/api/internal/modules/auth/` tests that add a Location | `backend-endpoint`, `backend-testing` | A04, D04, D05, H01, H08, S01, S15, S22 | `go -C apps/api test ./internal/modules/location/... ./internal/modules/auth/...` (fails first) | T5, T6, T17 |
| T7 | contract | openapi | `apps/api/openapi.json` | `frontend-api-client` | H06, H07 | `bun turbo run openapi --filter=@hris/api`, `bun turbo run build --filter=@hris/api-client`; see N5 | T18 |
| T8 | be | integrity tests, seed | `apps/api/internal/modules/location/`, `apps/api/cmd/seed/` | `backend-testing`, `backend-database` | D12, D14, S09, T07, T09, T10 | `go -C apps/api test -race ./internal/modules/location/... ./cmd/seed/...` | T7 |
| T9 | fe-map | dependency, settings, content policy | `apps/hr-web/package.json`, `bun.lock`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/src/server/env.test.ts`, `apps/hr-web/.env.example` | `frontend-security-review`, `frontend-testing` | FS08, FS13, FA16 | the tests of `start` and `env` (fail first); `bun audit`; the header check of N6 on the built app | T7 |
| T10 | fe-map | ui, map | `apps/hr-web/src/features/location/map/` | `frontend-ui`, `frontend-design`, `frontend-testing` | FA02, FA16, FU02, FU05 | tests of the folder (fail first); `bun .agents/skills/frontend-verify/scripts/verify-bundle.ts` after the build | T9 |
| T11 | fe | schema, labels, server functions, queries, group start | `apps/hr-web/src/features/location/` without `map/`, `apps/hr-web/src/features/company/`, `apps/hr-web/test/mock-api.ts` | `frontend-api-client`, `frontend-testing` | FA02, FA06, FD04, FF02, FS01, FS12, FQ04, FQ07 | the tests of both features (fail first) | T7 |
| T16 | fe | ui, infinite mode of the shared table | `packages/ui/src/components/`, only the files `data-table*` | `frontend-ui`, `frontend-testing` | FU01, FU04, FU05, FA16, FQ04 | the tests of `data-table` (fail first); `visual: infinite list, next page, failed page` | T7, merge of `feature/data-table` into `dev` and of `dev` into this branch |
| T12 | fe | route, list, menu | `apps/hr-web/src/app/(app)/group/locations/`, `apps/hr-web/src/app/(app)/c/$companyId/locations/`, `apps/hr-web/src/components/layout/`, `apps/hr-web/src/features/location/components/` | `frontend-route`, `frontend-ui`, `frontend-design`, `rbac` | FA01, FD04, FU01, FU04, FU06, FU09 | the tests of the feature and the menu; `visual: list, both modes` | T11, T16 |
| T13 | fe | form, status, delete | the same feature and route folders as T12 | `frontend-forms`, `frontend-ui`, `frontend-design`, `frontend-testing` | FD10, FD11, FF02, FF06, FU05 | the tests of the feature (fail first); `visual: new, detail, inactive, both modes`; the browser check of N6 on the built app | T10, T12 |
| T19 | be | operation `places/at`, contract | `apps/api/internal/platform/geocode/`, `apps/api/internal/modules/location/`, `apps/api/openapi.json` | `backend-endpoint`, `backend-testing`, `frontend-api-client` | C04, D03, D09, H01, H06, S01, S03, S09, S15, S21, S23 | `go -C apps/api test -race ./internal/platform/geocode/... ./internal/modules/location/... ./internal/app/...` (fails first); `bun turbo run openapi --filter=@hris/api`, only additions | T8 |
| T20 | fe | form layout | `apps/hr-web/src/features/location/` | `frontend-design`, `frontend-ui`, `frontend-forms`, `frontend-testing` | FU01, FU02, FU05, FF06, FQ04 | the tests of the feature (fail first); `visual: new, detail, reader, 1440, 1280, 1024, 390` | T13 |
| T21 | fe | search box, current position, content policy | `apps/hr-web/src/features/location/`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/router.tsx` | `frontend-ui`, `frontend-auth`, `frontend-testing` | FS08, FS11, FT05, FU05, FQ04 | the tests of the feature and of `start` (fail first); the header on the built app | T20 |
| T22 | fe | suggested address | `apps/hr-web/src/features/location/`, `apps/hr-web/test/mock-api.ts` | `frontend-api-client`, `frontend-forms`, `frontend-testing` | FA02, FS01, FS12, FF02, FQ04 | the tests of the feature (fail first); `visual: suggestion, no region` | T19, T21 |
| T14 | docs | docs | `docs/modules/location/`, `docs/modules/company/`, `docs/modules/README.md`, `docs/prd/README.md`, `docs/product-context.md`, `docs/architecture/`, `AGENTS.md`, `docs/uat/` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`; status `implemented`; runs before the last CODE review | T8, T13 |

Notes:

- N1, zone (T1): T4 uses the package only to refuse a point outside Indonesia (BR9), and ignores the zone that it found. The package takes a point and returns one of the three zones of ADR 0014, or "none". It maps `Asia/Pontianak` to `Asia/Jakarta`. One finder
  lives for the process, made by `internal/app`. The tests hold each place of the findings above.
- N2, search (T2): the package holds the client, its address check at the dial, the cache of 200 answers for 24 hours, and the limit of one call per second
  through `ratelimit`. A cache hit takes no place of the limit. The mutex of the cache never spans the network call. The tests use a local HTTP server and cover AB5
  and AB6, a slow answer, a second call in one second, and a log without the text. No test calls the public service.
- N3, module (T4): one service serves both modes, as `inPlace` does in `apps/api/internal/modules/organization/service_structure.go`. The point is checked before
  the transaction. The zone of the province is read inside it, only when the request has none. An insert takes one advisory lock per Company before it counts. A foreign key error of a delete maps to `in_use` for later modules; a test proves it
  with a temporary table.
- N4, rights (T4): six keys as in the module README, in the group "Lokasi" of the editor. `location_setup:read` and `:write` reference `company`. The system role
  gets them from the registry, as today.
- N5, contract (T7): `without_locations` is a new required field of an answer. It breaks the type check of the two handwritten fixtures and of `company.server.ts`.
  T11 fixes them. So at the Contract SHA, `bun turbo run check --filter=@hris/hr-web` fails only there.
- N6, map (T9, T10, T13): one component with the props point, radius, read-only, and a change callback. It loads MapLibre with a dynamic import, sets the worker address
  to the own origin, and shows the credit. Without `MAP_STYLE_URL` or after a load error, it shows its error state, and the form works. Two checks run on
  the built app, because the dev policy is weaker:
  - T9, header check: list each host that the style file of `MAP_STYLE_URL` names (tiles, glyphs, sprite). Build and start `hr-web` with and without the setting.
    The `Content-Security-Policy` of `/login` opens exactly those hosts, `blob:` images, and the own worker; without the setting it equals the one of today.
  - T13, browser check: the real page holds the map now, so nobody needs a temporary route. The orchestrator launches the Haiku runner on the built app of `fe`,
    with `fe-map` merged, before the CODE review of `fe`. It passes when tiles and the pin show, the console has no policy error, and the error state shows
    after a start without the setting. A fault in the map folder goes to `fe`, which owns that folder after the merge of `fe-map`.
- N7, `bun install` (T9): a worker may not run it. The orchestrator installs `maplibre-gl` in the worktree of `fe-map` before its launch, and T9 commits the lockfile.
- N8, `verify-greps.ts` rule 6e names each file that reaches a foreign host. When the map trips it, the orchestrator adds the file in T14, with the reason
  of ADR 0029. T14 then also runs `bun test ./.agents/skills`.
- N9, `check:refs`: it reports the folders of this plan that do not exist yet. The plan gate closes `scripts/` until the approval. So the approval commit
  adds them to `scripts/planned-paths.json`, and the orchestrator removes each one in the merge that creates it. Only the orchestrator writes that file.
- N10, D18: `geozone` holds the three zone names of ADR 0014, and the rule scan refused them. The orchestrator gave `check-backend-rules.ts` an exemption for the
  names in this one folder, with a test, and `rules.md` says so. A clock or a fixed offset stays refused there. The CODE review of `be-geo` covers this change.
- N11, D07: the scan refused the two coordinate columns of T3, which `data.md` of the module has as `DOUBLE PRECISION`. The rule protects amounts. The scan now lets
  `latitude` and `longitude` pass with that one type, with a test, and the type table of D07 says so. The orchestrator had accepted T3 without this scan.
- N12, migration (T15): it edits the migration of T3 in place, because no release and no `dev` has it. It adds `provinces` with its 38 rows, then
  `province_code` and `phone` to `locations` with their grants. `Down` drops both tables. A database that ran the old file needs one step down with the old
  file first. Only `hris_core_work_location` can have it. A test compares the 38 rows with `data.md`.
- N13, ADR number: `feature/data-table` took the number that the ADR of the map had, so the map is now ADR 0029. T4 corrects the number in the comments of `geocode` and `geozone`. That is
  the only change that the contract track makes there.
- N14, shared table: `feature/data-table` merges into `dev` first. The orchestrator then merges `dev` into this branch. Both change
  `openapi.json`, `permission/registry.go`, and `internal/app`. The orchestrator generates `openapi.json` again and never merges it by hand. When the
  contract track is done before that merge, the new SHA replaces the Contract SHA, before any frontend task starts.
- N15, infinite mode (T16): the pager of the table becomes one of two forms, numbered or infinite. The infinite form takes the count, whether more rows
  exist, the loading and the failed state, and one callback. An `IntersectionObserver` calls it. The numbered lists do not change.
- N16, region data (T17): the migration of T15 changes in place again: `provinces` stays, `locations.province_code` becomes `district_code`, `village_code`, and
  `postal_code`. The tables and the data of the levels below come before `locations`. Goose takes the SQL files and one Go migration. One exported function of the package
  `migrations` makes the provider, and `cmd/migrate`, `testkit`, and the tests of the package use it. The orchestrator makes the data file with a script in `/tmp/work-location/`
  and gives the worker its path and its SHA-256. The worker copies it and writes no row by hand. `testkit` names its template after the files, so its hash covers the new
  files too.
- N17, search (T18): the text becomes words of letters and digits, and only these words form the parameter of `to_tsquery('simple', …)`. So no operator of a person reaches it. `/regions`
  replaces `/provinces` of T5, which no client uses yet.
- N18, T13 in two parts (user, 2027-01-02: more parallel work): T13a makes the parts of the form as new files on the branch `fe-form`, beside T12 and T10. It adds no
  route, and takes the map as a slot. T13b runs on `fe` after the merge of `fe-form` and `fe-map`: the routes, the links of the list, the map in its slot, and the visual checks. The security
  gate and the CODE review of `fe` cover both parts.

- N19, third change (user, 2027-01-02): a new layout of the form, the search in the map, and the current position with a suggested address. It adds T19 to T22. The user approved the
  layout from a mockup, and chose the suggested address in the same dialog. T19 runs on its own branch beside T20 and T21. It merges into the plan branch, and the
  plan branch merges into `fe` before T22. The security gate and the CODE review of `fe` run after T22.
- N20, region of a position (T19): one query reads the candidates of the names, and Go chooses by the rule of `api.md`. The tests hold the answers of public places: a clear village,
  a village and a district with one name, a district with the name of its regency, and no match. No test calls the public service.
- N21, policy report (T21): the built app reports one blocked `eval` on each page, because a schema is made before `router.tsx` sets `jitless` for Zod. Nothing breaks. The setting
  moves before the first schema, and a check on the built app shows no report.

## Proof of each rule

| Rule | Test | Task |
|---|---|---|
| BR1, AC1, AB1 | each operation with an id of PT B, in both modes: 404 | T4, T8 |
| BR2, BR3, AC2, AC3 | HTTP: taken code and name with other capitals, free in PT B, empty address | T4 |
| BR4, BR5, BR6, AC4, AC5, AC6 | HTTP: unknown kind, half a point, radius 49, 50, 250, 1000, 1001; the checks of the table | T3, T4 |
| BR7, AC7, AC8 | migration: 38 provinces with their zones; HTTP: zone from the district, no and unknown district | T15, T18 |
| BR17, BR18, AC18, AC19 | migration: a village of another district, 4 digits; HTTP: default and corrected postal code | T17, T18 |
| BR19, AC20 | HTTP: code, two words, a district, 20 results, operators and only signs as text; component: a choice fills the fields | T18, T13 |
| BR8, AC9 | HTTP: corrected zone with and without a point, unknown zone; component: a province fills the zone, the note shows | T4, T13 |
| BR9, AC10 | `geozone`: places in and outside Indonesia; HTTP: Singapore is 422 | T1, T4 |
| BR16, AC17 | migration and HTTP: 30 and 31 characters, empty | T15, T4 |
| FD04, infinite list | component: next page at the end, one at a time, a failed page keeps the rows | T16, T12 |
| BR10, AC11, AB2 | HTTP: status, refused change; two parallel changes with one version | T4, T8 |
| BR11, AC12 | HTTP: delete with and without the right; delete of a used row | T4 |
| BR12, AC13 | component: typing sends nothing, the button sends one call | T13 |
| BR29, AC29, AC30 | component: no call before the press, each failure, a late answer, a press during a save | T21 |
| BR30, AC31, AB12 | HTTP: N20, 401, 403, 404 of PT B, Singapore is 422 without an outbound call; component: fills after the press only | T19, T22 |
| BR13, AC14 | HTTP: save with the search off; component: map and search fail, the form saves | T5, T10, T13 |
| BR14, AC15 | component: credit at the map and the results; UAT | T10, T13 |
| BR15, AC16 | HTTP: an inactive Location does not count; component: the fifth step | T6, T11 |
| AB3 | HTTP: call 21 of a person is 429; `geocode`: one call per second | T2, T5 |
| AB4, AB5, AB6 | `geocode`: text with an address in it, redirect, internal address, huge body, wrong coordinate | T2 |
| 401, 403, audit | each operation in both modes; one entry per mutation without a value | T4, T5 |
| Limit 500, race | two parallel adds at 499: one is refused | T8 |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract | claude:sonnet | plan worktree, `feature/work-location` | `apps/api/migrations/`, `apps/api/cmd/migrate/`, `apps/api/internal/platform/testkit/`, one line of `apps/api/cmd/api/main.go` (T5), `apps/api/sqlc.yaml`, `apps/api/.env.example`, `apps/api/internal/modules/location/`, `apps/api/internal/modules/company/`, `apps/api/internal/modules/auth/`, `apps/api/internal/app/`, `apps/api/internal/platform/permission/`, `apps/api/openapi.json`, the comments of N13 | `apps/hr-web/`, `packages/`, the folders of `be-geo` except N13 |
| be-geo | claude:sonnet | `feature/work-location-be-geo` | `apps/api/internal/platform/geozone/`, `apps/api/internal/platform/geocode/`, `apps/api/go.mod`, `apps/api/go.sum` | every other path |
| be | claude:sonnet | `feature/work-location-be` | `apps/api/internal/modules/location/`, `apps/api/cmd/seed/`, after the contract SHA | `apps/hr-web/`, `packages/`, the other backend folders |
| fe-map | claude:sonnet | `feature/work-location-fe-map` | `apps/hr-web/package.json`, `bun.lock`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/src/server/env.test.ts`, `apps/hr-web/.env.example`, `apps/hr-web/src/features/location/map/` | every other path |
| fe | claude:sonnet | `feature/work-location-fe` | `apps/hr-web/src/features/location/` without `map/` until `fe-map` is merged and closed, then with it, `apps/hr-web/src/features/company/`, `apps/hr-web/test/mock-api.ts`, `apps/hr-web/src/components/layout/`, the two route folders `locations/`, the generated `routeTree.gen.ts`, the files `data-table*` of `packages/ui/src/components/` | `apps/api/`, every other path of `packages/`, the files of `fe-map` |
| fe-form | claude:sonnet | `feature/work-location-fe-form`, from `5bc0de1` | only new files: `apps/hr-web/src/features/location/location.form*.ts`, and in `components/` there `location-form*`, `region-box*`, `place-search*`, `location-actions*` (N18) | every other path |
| be, T19 | claude:sonnet | `feature/work-location-be2`, from `08db754` | `apps/api/internal/platform/geocode/`, `apps/api/internal/modules/location/`, `apps/api/openapi.json`. `be-geo`, `contract`, and `be` are merged and closed, so no other track writes there | every other path |
| fe, T20 to T22 | claude:sonnet | `feature/work-location-fe` | `apps/hr-web/src/features/location/`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/router.tsx`, the two route folders `locations/`; T22 also `apps/hr-web/test/mock-api.ts` | `apps/api/`, `packages/` |
| docs | orchestrator | `feature/work-location`, after the tracks merge | `docs/`, `AGENTS.md`, `.agents/` for N8, `scripts/planned-paths.json` for N9 | `apps/`, `packages/` |

Order: `be-geo` and T3 start together. `be-geo` merges into the plan branch before T4. `be`, `fe`, and `fe-map` each start from the Contract SHA and wait for none of the others:
`be` on the first machine, `fe` and `fe-map` on the second. T16 and then T12 also wait for the merge of N14. `fe-map` merges into the
branch of `fe` before T13. T15 comes before T4. T5 and T6 write the same folders, so they run one after the other. Each track passes its security gate and its CODE review before its merge.
Third change (N19): T19 runs beside T20. T20, T21, and T22 run one after the other in one worktree. T19 passes its two gates and merges into the plan branch. The plan branch then merges
into `fe`, and T22 starts. The tracks `csv` and `contract` of the import start at once, because they write only `apps/api/`. The track `fe` of the import starts after the merge of `fe`.

## Execution Context

- Execution mode: 1 (full execution). Design and plan approved by the user on 2027-01-02, with every ASSUMPTION row. Changed design and plan
  (T15, T16, T4, T5, T12, T13): approved by the user on 2027-01-02, after a summary of the changes ("Kerjakan hingga ARC roles"). The region (T17, T18): chosen by the
  user in a dialog on 2027-01-02
- Push: the plan branch after each finished stage (user), so that another machine can continue
- Session environment: Env: local-dev · Harness: orca 1.4.329 · Session: claude:opus-5-6
- Transport: orca
- Orchestrator: claude:opus-5-6 (this session)
- Doc author: claude:opus-5-6 (this session)
- Doc reviewer: codex:gpt-6-luna medium
- Main executor (contract): claude:sonnet
- Parallel executors: be-geo = claude:sonnet, be = claude:sonnet, fe-map = claude:sonnet, fe (hr-web) = claude:sonnet
- Code reviewer: codex:gpt-6-luna medium
- Review cap: 5
- Finish: push, draft PR, and CI check; the merge into `dev` waits for the user
- GitHub tracking: yes (milestone, because the owner may continue the work on another machine)
- UAT: runs (live Orca browser, Claude Haiku, effort high, desktop)
- Team mode: solo
- Positions: the owner holds each one. The first machine stopped after T1, T2, and T3. A second machine does the
  change of the design, T15, and T4 to T7 with their gates, and pushes the Contract SHA. After it, the
  first machine does T8 (`be`), and the second machine does `fe-map` and `fe` (T9 to T13, T16) (user, 2027-01-02)
- Hand-off after T3: another machine of the owner continues from the pushed branch `feature/work-location`, with `.agents/prompt-pipeline.md` or
  `.agents/prompt-execution.md` and this plan. One machine at a time writes one track. State at the stop:
  - T1, T2, and T3 are on this branch, each with an approved CODE review. The track `be-geo` is merged and closed.
  - The contract track is done: T15, T4, T5, T6, T17, T18, and T7. `dev` with the shared table is merged (N14), so T16 and T12 wait for nothing else.
  - T8 is done, and the track `be` is merged and closed. The first machine has no open task.
  - Next: T11, T16, T12, and T13 on the second machine, from the Contract SHA. Then it does T14, the UAT, and the finish.
  - Only the second machine (ARC) changes a migration, a key, a DTO, or `openapi.json`. T8 reports such a need in the issue of `be` and waits.
  - For T8, read "What T8 must do" in `docs/reviews/2027-01-02-work-location-contract-security.md`.
  - For T5, read "For the contract track" in `docs/reviews/2027-01-02-work-location-be-geo-security.md`.
  - The migration grants `UPDATE` on named columns only, so T4 cannot change `id`, `company_id`, or `created_at`.
- QA report: `PENDING`
- Contract SHA: ac7b785077856c3878468d88c8338a97fe263764. Start each track from the next commit of this branch, which only adds the records of the lock
- Fork SHA: be-geo 76cafad; be, fe, and fe-map the Contract SHA
- Base commit: 8fbab261daebb480d5f553789ba1d29fb5814d66 (CI green)
- Environment per track: contract and be-geo run tests only (`hris_core_test_*`, Redis index 7). The migration check uses the database
  `hris_core_work_location`. The running servers for the browser checks: `PENDING`

## GitHub

- Milestone: #1
- Issues: contract #4, be-geo #5, be #6, fe-map #7, fe #8, docs #9
- Branch cleanup: auto-delete (repo default)

## Ledger

Format and writer: `docs/ai-development-flow.md` §7. One row per task, launch, and stage; one row per review loop,
written when it ends.

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN | – | codex:gpt-6-luna | 690e9b7 → 7812049 | worker-start, Orca | r1–r2 APPROVED 7812049 | `docs/reviews/2027-01-02-work-location-design-r{1..2}.md` |
| review-PLAN | – | codex:gpt-6-luna | 0e9aa34 → 02c6185 | worker-start, Orca | r1–r3 APPROVED 02c6185 | `docs/reviews/2027-01-02-work-location-plan-r{1..3}.md` |
| readiness | – | claude:sonnet, codex:gpt-6-luna | – | probe in a throwaway worktree | 0 | claude 2.1.358: two commits, PostgreSQL and Redis reachable, `worker_done` arrived; codex 0.180.0: five reviews with a clean worktree |
| task | T3 | claude:sonnet | 76cafad → 662f9ae | worker-start, Orca; `go test ./migrations/...` | 0 | rerun by the orchestrator: up, down, up on `hris_core_work_location`, and the package tests |
| task | T1, T2 | claude:sonnet | 76cafad → aa3da81 | worker-start, Orca; `go test -race` on both packages | 0 | rerun by the orchestrator; security gate closed: `docs/reviews/2027-01-02-work-location-be-geo-security.md` |
| review-CODE | be-geo | codex:gpt-6-luna | 872d73b → aa3da81 | worker-start, Orca | r1–r2 APPROVED aa3da81 | `docs/reviews/2027-01-02-work-location-code-be-geo-r{1..2}.md` |
| merge | be-geo | claude:opus-5-6 | aa3da81 → 68cdaaf | `git merge --no-ff` | 0 | build, lint, and the tests of `geocode`, `geozone`, `archtest`, and `migrations` after the merge |
| review-CODE | T3, rule scan | codex:gpt-6-luna | c5d9dc6 → aa51fc4 | worker-start, Orca | r1–r2 APPROVED aa51fc4 | `docs/reviews/2027-01-02-work-location-code-t3-r{1..2}.md` |
| review-PLAN | change of T15, T16 | codex:gpt-6-luna | d6d310c → e329df8 | worker-start, Orca | r4 APPROVED e329df8 | `docs/reviews/2027-01-02-work-location-plan-r4.md` |
| task | T15 | claude:sonnet | dde7b79 → 96b2ced | worker-start, Orca; `go test -race ./migrations/...`; `backend-verify.ts --skip test,web` | 0 | both rerun by the orchestrator; up, down, up on `hris_core_work_location` by the worker |
| review-DESIGN | change of the zone and the list | codex:gpt-6-luna | d6d310c → 725b3a7 | worker-start, Orca | r3–r5 APPROVED 725b3a7 | `docs/reviews/2027-01-02-work-location-design-r{3..5}.md` |
| task | T4 | claude:sonnet | 725b3a7 → 2366009 | worker-start, Orca; `go test -race` of location, permission, company, app, archtest; `backend-verify.ts --skip test,web` | 0 | both rerun by the orchestrator; RED was a compile failure only |
| review-DESIGN | region and postal code | codex:gpt-6-luna | 1165f32 → 0d4ddfd | worker-start, Orca | r6–r7 APPROVED 0d4ddfd | `docs/reviews/2027-01-02-work-location-design-r{6..7}.md` |
| review-PLAN | T17, T18 | codex:gpt-6-luna | 1165f32 → 0d4ddfd | worker-start, Orca | r5–r6 APPROVED 0d4ddfd | `docs/reviews/2027-01-02-work-location-plan-r{5..6}.md` |
| task | T5 | claude:sonnet | 18723ab → 8402832 | worker-start, Orca; `go test -race` of location, app, archtest | 0 | RED by behavior; rerun by the orchestrator after T7 |
| task | T6 | claude:sonnet | 8402832 → 6766805 | worker-start, Orca; `go test -race` of location, auth, app, archtest, db | 0 | RED by behavior; rerun by the orchestrator after T7 |
| task | T7, first run | claude:sonnet | 6766805 → 939d17c | worker-start, Orca; `backend-verify.ts --skip test,web`; build of `api-client` | 0 | only additions in `openapi.json`; the type check of `hr-web` fails at one place (N5); T7 runs again after T18 |
| task | T17 | claude:sonnet | 0d4ddfd → 556976b | worker-start, Orca; `go test -race` of migrations, cmd/migrate, testkit, company | 0 | up, down, up by the worker. Package `company`: 10 s before, 20 s with all regions, 10 s after the file copy of `556976b` |
| merge | T17 | claude:opus-5-6 | 556976b → 755ccb1 | `git merge --no-ff` | 0 | `go build ./...`; the tests of `location` and `auth` wait for T18 |
| task | T18 | claude:sonnet | 292bc00 → 1db7bc2 | worker-start, Orca; `go test -race` of location, auth, app, archtest, db, migrations; `backend-verify.ts --skip test,web` | 0 | RED by behavior; both rerun by the orchestrator; search of a region 0.1 to 72 ms |
| task | T7, second run | claude:sonnet | 1db7bc2 → 8590654 | worker-start, Orca; build of `api-client`; type check of `hr-web` | 0 | the type check fails at one place (N5) |
| merge | `dev` with `feature/data-table` (N14) | claude:opus-5-6 | b62e0eb → 1a0983e | `git merge --no-ff`; `go test -race ./...`; `backend-verify.ts --skip test,web`; the docs checks | 0 | `openapi.json` generated again: 12 new paths, one extended `required`, nothing removed. One sign-in test hit its time limit at load 25 and passed 3 of 3 alone. The lessons of this branch are now L008 and L009 |
| security | contract | claude:sonnet | 1a0983e → e6b436e | worker-start, Orca, fresh session; scratch tests through an overlay | 0 | one medium, four low: `docs/reviews/2027-01-02-work-location-contract-security.md` |
| task | fixes of the security gate | claude:sonnet | a0e121a → d3348d6 | worker-start, Orca; `go test -race` of location, company, apierror, migrations, archtest; `backend-verify.ts --skip test,web` | 0 | RED by behavior for SR1, SR2, SR4; both rerun by the orchestrator; gate closed |
| task | fixes of CODE round 1 | claude:sonnet | 14b2eda → a424111 | worker-start, Orca; `go test -race` of location, app, archtest; `backend-verify.ts --skip test,web` | 0 | both rerun by the orchestrator |
| review-CODE | contract | codex:gpt-6-luna | b62e0eb → ac7b785 | worker-start, Orca; seven slices, then one delta round | r1–r2 APPROVED ac7b785 | `docs/reviews/2027-01-02-work-location-code-contract-r{1..2}.md` |
| task | T9, T10 | claude:sonnet | b925f77 → 9b2893d | worker-start, Orca; tests of the map and of `start`; build; `verify-bundle.ts` | 0 | the type check waits for the fix of N5 on `fe` |
| security | fe-map | claude:sonnet | 9b2893d → 5ecedb6 | worker-start, Orca, fresh session; probe on the built app | 0 | one medium, two low, one note: `docs/reviews/2027-01-02-work-location-fe-map-security.md` |
| task | fixes of the security gate, fe-map | claude:sonnet | 5ecedb6 → f796bc6 | worker-start, Orca; the same probe again | 0 | another host got 4 requests before and 0 after; lint and 111 tests rerun by the orchestrator; gate closed |
| task | T11, T16 | claude:sonnet | b925f77 → 5bc0de1 | worker-start, Orca; lint, type check, tests of both | 0 | rerun by the orchestrator |
| task | T12 | claude:sonnet | 5bc0de1 → 8327d7f | worker-start, Orca; lint, type check, tests, greps, bundle; Orca browser | 0 | RED by behavior; lint, type check, and 348 tests rerun by the orchestrator; `visual:` both modes, next page, failed page at 1440, 1024, and 390 |
| review-CODE | fe-map | codex:gpt-6-luna | b925f77 → f796bc6 | worker-start, Orca; two slices | r1 APPROVED f796bc6 | `docs/reviews/2027-01-02-work-location-code-fe-map-r1.md` |
| merge | fe-map | claude:opus-5-6 | f796bc6 → e4fe58b | `git merge --no-ff` | 0 | the type check waits for the merge of `fe` (N5) |
| task | T13a | claude:sonnet | 5bc0de1 → dcc95ae | worker-start, Orca; lint, type check, tests, greps | 0 | RED by behavior; lint, type check, and 260 tests of `location` rerun by the orchestrator; no browser check: T13b does it |
| task | T8, races and repeats | claude:sonnet | b925f77 → 6f8ae42 | worker-start, Orca; `go test -race ./internal/modules/location/...`; the race tests 10 times | 0 | each test failed once on a broken guard; no defect of the module found |
| task | T8, statement counts and isolation | claude:sonnet | b925f77 → 1255531 | worker-start, Orca; `go test -race ./internal/modules/location/...` | 0 | each test failed once on a broken form of the code |
| task | T8, seed | claude:sonnet | b925f77 → ba4e3b9 | worker-start, Orca; `go test -race ./cmd/seed/...` | 0 | RED by behavior; five invented Locations in the two active seed Companies |
| merge | the three parts of T8 | claude:opus-5-6 | b925f77 → ed75f2b | `git merge --no-ff`; `go test -race` of location and cmd/seed; lint, sqlc, vuln, openapi, rule scan | 0 | run by the orchestrator after the merge; `openapi.json` unchanged |
| security | be | claude:opus-5-6 | ed75f2b → 37f73cf | the orchestrator session, which wrote none of the code | 0 | no finding; gate closed: `docs/reviews/2027-01-02-work-location-be-security.md` |
| review-CODE | be | codex:gpt-6-luna | b925f77 → 37f73cf | worker-start, Orca; two slices | r1 APPROVED 37f73cf | `docs/reviews/2027-01-02-work-location-code-be-r1.md` |
| merge | be | claude:opus-5-6 | 37f73cf → e6edf68 | `git merge --no-ff` | 0 | `apps/api` equals the tested commit |
| task | T13b, T13c | claude:sonnet | 989333a → 8b1ba29 | worker-start, Orca; lint, type check, tests, build, greps, bundle; Orca browser | 0 | 1,403 `hr-web` and 228 `ui` tests rerun by the orchestrator; one policy report left (N21) |
| merge | plan branch into fe | claude:opus-5-6 | 8b1ba29 → fad235a | `git merge --no-ff` | 0 | one conflict in `scripts/planned-paths.json`: only the import paths stay |
| task | T19 | claude:sonnet | 08db754 → 408b78f | worker-start, Orca; `go test -race` of geocode, location, app, archtest; `backend-verify.ts --skip test,web` | 0 | both rerun by the orchestrator without the cache; `openapi.json` only adds |
| security | T19 | claude:sonnet | 08db754 → 408b78f | the building session; the orchestrator read the code | 0 | one low, three notes: `docs/reviews/2027-01-02-work-location-t19-security.md` |
| task | T20 | claude:sonnet | fad235a → 5914c60 | worker-start, Orca; tests of the feature; Orca browser | 0 | RED by behavior; `visual:` new, detail, inactive at 1440, 1280, 1024, 390 |
| task | T21 | claude:sonnet | 5914c60 → 4ddd06c | worker-start, Orca; lint, type check, 1,428 tests, build, greps, bundle; built app | 0 | lint, type check, tests, and greps rerun by the orchestrator; no policy report left (N21) |
| review-CODE | T19 | codex:gpt-6-luna | 08db754 → 408b78f | worker-start, Orca | r1 APPROVED 408b78f | `docs/reviews/2027-01-02-work-location-code-t19-r1.md` |
| merge | T19 | claude:opus-5-6 | 408b78f → 50bd795 | `git merge --no-ff` | 0 | `apps` and `packages` equal the reviewed commit |
| merge | plan branch into fe | claude:opus-5-6 | 4ddd06c → c35773c | `git merge --no-ff` | 0 | the API of the track runs the new build |
| task | T22 | claude:sonnet | c35773c → 6c3742c | worker-start, Orca; tests of the feature; lint, type check, build, greps, bundle; Orca browser | 0 | RED by behavior; lint, type check, 1,471 `hr-web` and 228 `ui` tests rerun by the orchestrator; `visual:` suggestion, applied, no region, nothing found at 1440 and 390 |
| security | fe | claude:sonnet | 6c3742c → 8df6b3f | worker-start, Orca, fresh session; scratch probes | 0 | one low, two notes: `docs/reviews/2027-01-02-work-location-fe-security.md` |
| task | fixes of the security gate, fe | claude:sonnet | 8df6b3f → f71fe69 | worker-start, Orca; lint, type check, tests, build, greps, bundle | 0 | RED by behavior; lint, type check, and tests rerun by the orchestrator; gate closed |
| review-CODE | fe | codex:gpt-6-luna | b925f77 → fd8ea20 | worker-start, Orca; four slices, then one delta round; one fix by claude:sonnet | r1–r2 APPROVED fd8ea20 | `docs/reviews/2027-01-02-work-location-code-fe.md` |
| merge | fe | claude:opus-5-6 | fd8ea20 → the merge commit "Merge track fe of the work locations" | `git merge --no-ff` | 0 | one conflict in `scripts/planned-paths.json`: only the two import paths stay |

## Record

UAT: passed, `docs/uat/2027-01-02-work-location.md`
UAT sign-off: UAT ok (user, 2027-01-02)
