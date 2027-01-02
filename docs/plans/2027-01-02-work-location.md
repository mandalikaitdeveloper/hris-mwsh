# Plan: work locations

Date: 2027-01-02 · Branch: `feature/work-location` (flow §2.0) · Tier: Full
Modules: [location](../modules/location/README.md) · Apps: `hr-web`

## Change brief

Each Company gets a list of its work locations, in the Company mode and the Group mode of `hr-web`. A Location has a code, a name, a kind, an address, an
optional point with a radius, and a time zone. The server computes the zone from the point. The employee module and attendance use the list later.

- Rules and examples: [README](../modules/location/README.md), BR1 to BR15, AC1 to AC16, AB1 to AB6. Ready: 2027-01-02, user.
- Screens, operations, tables, flows: [ui.md](../modules/location/ui.md), [api.md](../modules/location/api.md),
  [data.md](../modules/location/data.md), [flow.md](../modules/location/flow.md). Map and search: [ADR 0028](../architecture/0028-map-and-address-search.md).
- Non-goals: the assignment of an Employee to a Location, attendance, schedules, an own map server.
- ASSUMPTION rows that the start bundle shows: the address is required and the name is unique; a point outside Indonesia is refused; a deactivation
  needs no reason; at most 500 Locations per Company; the Group mode shows one Company at a time; a change of a point never changes an old record.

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
| T4 | contract | module, operations | `apps/api/internal/modules/location/`, `apps/api/internal/platform/permission/`, `apps/api/internal/modules/company/`, `apps/api/internal/app/`, `apps/api/sqlc.yaml` | `backend-module`, `backend-auth`, `rbac`, `backend-testing` | A01, A04, E03, D10, D12, D14, H01, H08, S01, S02, S09, S14, S27 | tests of `location`, `permission`, `company`, and `app` (fail first) | T1, T3 |
| T5 | contract | operations places and zone | `apps/api/internal/modules/location/`, `apps/api/internal/app/`, `apps/api/.env.example` | `backend-endpoint`, `backend-testing` | C04, D03, H01, S01, S04, S15, S21 | tests of `location` and `app` (fail first) | T2, T4 |
| T6 | contract | setup summary | `apps/api/internal/modules/auth/`, `apps/api/internal/modules/location/`, `apps/api/internal/app/` | `backend-endpoint`, `backend-testing` | A02, A03, D09, H06 | `go -C apps/api test ./internal/modules/auth/... ./internal/archtest/...` (fails first) | T4 |
| T7 | contract | openapi | `apps/api/openapi.json` | `frontend-api-client` | H06, H07 | `bun turbo run openapi --filter=@hris/api`, `bun turbo run build --filter=@hris/api-client`; see N5 | T5, T6 |
| T8 | be | integrity tests, seed | `apps/api/internal/modules/location/`, `apps/api/cmd/seed/` | `backend-testing`, `backend-database` | D12, D14, S09, T07, T09, T10 | `go -C apps/api test -race ./internal/modules/location/... ./cmd/seed/...` | T7 |
| T9 | fe-map | dependency, settings, content policy | `apps/hr-web/package.json`, `bun.lock`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/src/server/env.test.ts`, `apps/hr-web/.env.example` | `frontend-security-review`, `frontend-testing` | FS08, FS13, FA16 | the tests of `start` and `env` (fail first); `bun audit`; the header check of N6 on the built app | T7 |
| T10 | fe-map | ui, map | `apps/hr-web/src/features/location/map/` | `frontend-ui`, `frontend-design`, `frontend-testing` | FA02, FA16, FU02, FU05 | tests of the folder (fail first); `bun .agents/skills/frontend-verify/scripts/verify-bundle.ts` after the build | T9 |
| T11 | fe | schema, labels, server functions, queries, group start | `apps/hr-web/src/features/location/` without `map/`, `apps/hr-web/src/features/company/`, `apps/hr-web/test/mock-api.ts` | `frontend-api-client`, `frontend-testing` | FA02, FA06, FD04, FF02, FS01, FS12, FQ04, FQ07 | the tests of both features (fail first) | T7 |
| T12 | fe | route, list, menu | `apps/hr-web/src/app/(app)/group/locations/`, `apps/hr-web/src/app/(app)/c/$companyId/locations/`, `apps/hr-web/src/components/layout/`, `apps/hr-web/src/features/location/components/` | `frontend-route`, `frontend-ui`, `frontend-design`, `rbac` | FA01, FD04, FU01, FU04, FU06, FU09 | the tests of the feature and the menu; `visual: list, both modes` | T11 |
| T13 | fe | form, status, delete | the same feature and route folders as T12 | `frontend-forms`, `frontend-ui`, `frontend-design`, `frontend-testing` | FD10, FD11, FF02, FF06, FU05 | the tests of the feature (fail first); `visual: new, detail, inactive, both modes`; the browser check of N6 on the built app | T10, T12 |
| T14 | docs | docs | `docs/modules/location/`, `docs/modules/company/`, `docs/modules/README.md`, `docs/prd/README.md`, `docs/product-context.md`, `docs/architecture/`, `AGENTS.md`, `docs/uat/` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`; status `implemented`; runs before the last CODE review | T8, T13 |

Notes:

- N1, zone (T1): the package takes a point and returns one of the three zones of ADR 0014, or "none". It maps `Asia/Pontianak` to `Asia/Jakarta`. One finder
  lives for the process, made by `internal/app`. The tests hold each place of the findings above.
- N2, search (T2): the package holds the client, its address check at the dial, the cache of 200 answers for 24 hours, and the limit of one call per second
  through `ratelimit`. A cache hit takes no place of the limit. The mutex of the cache never spans the network call. The tests use a local HTTP server and cover AB5
  and AB6, a slow answer, a second call in one second, and a log without the text. No test calls the public service.
- N3, module (T4): one service serves both modes, as `inPlace` does in `apps/api/internal/modules/organization/service_structure.go`. The zone is computed before
  the transaction. An insert takes one advisory lock per Company before it counts. A foreign key error of a delete maps to `in_use` for later modules; a test proves it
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
  of ADR 0028. T14 then also runs `bun test ./.agents/skills`.
- N9, `check:refs`: it reports the folders of this plan that do not exist yet. The plan gate closes `scripts/` until the approval. So the approval commit
  adds them to `scripts/planned-paths.json`, and the orchestrator removes each one in the merge that creates it. Only the orchestrator writes that file.
- N10, D18: `geozone` holds the three zone names of ADR 0014, and the rule scan refused them. The orchestrator gave `check-backend-rules.ts` an exemption for the
  names in this one folder, with a test, and `rules.md` says so. A clock or a fixed offset stays refused there. The CODE review of `be-geo` covers this change.
- N11, D07: the scan refused the two coordinate columns of T3, which `data.md` of the module has as `DOUBLE PRECISION`. The rule protects amounts. The scan now lets
  `latitude` and `longitude` pass with that one type, with a test, and the type table of D07 says so. The orchestrator had accepted T3 without this scan.

## Proof of each rule

| Rule | Test | Task |
|---|---|---|
| BR1, AC1, AB1 | each operation with an id of PT B, in both modes: 404 | T4, T8 |
| BR2, BR3, AC2, AC3 | HTTP: taken code and name with other capitals, free in PT B, empty address | T4 |
| BR4, BR5, BR6, AC4, AC5, AC6 | HTTP: unknown kind, half a point, radius 49, 50, 250, 1000, 1001; the checks of the table | T3, T4 |
| BR7, BR8, BR9, AC7 to AC10 | HTTP and `geozone`: each place, a zone with a point, no zone without one | T1, T4 |
| BR10, AC11, AB2 | HTTP: status, refused change; two parallel changes with one version | T4, T8 |
| BR11, AC12 | HTTP: delete with and without the right; delete of a used row | T4 |
| BR12, AC13 | component: typing sends nothing, the button sends one call | T13 |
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
| contract | claude:sonnet | plan worktree, `feature/work-location` | `apps/api/migrations/`, `apps/api/sqlc.yaml`, `apps/api/.env.example`, `apps/api/internal/modules/location/`, `apps/api/internal/modules/company/`, `apps/api/internal/modules/auth/`, `apps/api/internal/app/`, `apps/api/internal/platform/permission/`, `apps/api/openapi.json` | `apps/hr-web/`, `packages/`, the folders of `be-geo` |
| be-geo | claude:sonnet | `feature/work-location-be-geo` | `apps/api/internal/platform/geozone/`, `apps/api/internal/platform/geocode/`, `apps/api/go.mod`, `apps/api/go.sum` | every other path |
| be | claude:sonnet | `feature/work-location-be` | `apps/api/internal/modules/location/`, `apps/api/cmd/seed/`, after the contract SHA | `apps/hr-web/`, `packages/`, the other backend folders |
| fe-map | claude:sonnet | `feature/work-location-fe-map` | `apps/hr-web/package.json`, `bun.lock`, `apps/hr-web/src/start.ts`, `apps/hr-web/src/start.test.ts`, `apps/hr-web/src/server/env.ts`, `apps/hr-web/src/server/env.test.ts`, `apps/hr-web/.env.example`, `apps/hr-web/src/features/location/map/` | every other path |
| fe | claude:sonnet | `feature/work-location-fe` | `apps/hr-web/src/features/location/` without `map/` until `fe-map` is merged and closed, then with it, `apps/hr-web/src/features/company/`, `apps/hr-web/test/mock-api.ts`, `apps/hr-web/src/components/layout/`, the two route folders `locations/`, the generated `routeTree.gen.ts` | `apps/api/`, `packages/`, the files of `fe-map` |
| docs | orchestrator | `feature/work-location`, after the tracks merge | `docs/`, `AGENTS.md`, `.agents/` for N8, `scripts/planned-paths.json` for N9 | `apps/`, `packages/` |

Order: `be-geo` and T3 start together. `be-geo` merges into the plan branch before T4. `be`, `fe`, and `fe-map` start together from the Contract SHA. `fe-map` merges into the
branch of `fe` before T13. Each track passes its security gate and its CODE review before its merge.

## Execution Context

- Execution mode: 1 (full execution). Design and plan approved by the user on 2027-01-02, with every ASSUMPTION row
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
- Positions: the owner holds each one. This machine stopped after T1, T2, and T3 (user, 2027-01-02). It changes the earlier stop after T7
- Hand-off: another machine of the owner continues from the pushed branch `feature/work-location`, with `.agents/prompt-pipeline.md` or
  `.agents/prompt-execution.md` and this plan. One machine at a time writes one track. State at the stop:
  - T1, T2, and T3 are on this branch, each with an approved CODE review. The track `be-geo` is merged and closed.
  - Next: T4 by the contract executor, then T5, T6, and T7. No Contract SHA exists, so no frontend task may start.
  - For T5, read "For the contract track" in `docs/reviews/2027-01-02-work-location-be-geo-security.md`.
  - The migration grants `UPDATE` on named columns only, so T4 cannot change `id`, `company_id`, or `created_at`.
- QA report: `PENDING`
- Contract SHA: `PENDING`
- Fork SHA: be-geo 76cafad; be, fe, and fe-map `PENDING` (the Contract SHA)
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

## Record

UAT: `PENDING`
UAT sign-off: `PENDING`
