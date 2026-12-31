# Plan: API foundation and sign-in

Date: 2026-12-31 · Branch: `feature/api-foundation-sign-in` (flow §2.0) · Tier: Full
Modules: [auth](../modules/auth/README.md) · Apps: `-` (the API serves both; no screen in this job)

## Discovery

The requirements are in [the auth module](../modules/auth/README.md). The platform part has no business rule of its own: ADR 0001 to
0004, 0006, 0009, 0010, and `backend-dev-flow/references/bootstrap.md` decide it.

## Change brief

- The first application code: `apps/api` with the platform, a database, a worker, and the sign-in for both apps.
- One Account and one password. The HR app also asks for a code, unless the device is trusted. HR gives access by a one-time link.
- Design: [README](../modules/auth/README.md), [data](../modules/auth/data.md), [flow](../modules/auth/flow.md),
  [api](../modules/auth/api.md), [ADR 0022](../architecture/0022-sign-in-and-rights.md),
  [ADR 0015](../architecture/0015-company-of-an-employee-session.md).
- Non-goals: screens, `packages/api-client`, operations for Companies, Employees, and roles, CI, a deploy. BR30 is not in this job
  (README → Clarifications), and BR25 belongs to the sign-in screens.
- Ready: 2026-12-31. The start bundle shows each `ASSUMPTION` row of the README → Clarifications.

## Tasks

`M` = `apps/api/internal/modules/auth/`, `P` = `apps/api/internal/platform/`. Each `go test` runs with `go -C apps/api test`.

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T0 | docs | checker | `scripts/check-agent-refs.ts`, `scripts/check-agent-refs.test.ts` | `module-documentation` | – | `bun test scripts/check-agent-refs.test.ts` with a plan of 16 tasks (fails first); `bun run check:refs` | – |
| T1 | be | module setup | `apps/api/go.mod`, `apps/api/go.sum`, `apps/api/sqlc.yaml`, `apps/api/.golangci.yml`, `apps/api/package.json`, `apps/api/.env.example`, `package.json`, `turbo.json`, `bun.lock` | `backend-dev-flow` | G13, G15, S04 | `go build ./...` and `golangci-lint config verify` in `apps/api` | T0 |
| T2 | be | migration, platform | `apps/api/migrations/`, `apps/api/cmd/migrate/` | `backend-database` | D01, S17 | goose up, down, up on the job database; the role `hris_app` owns nothing | T1 |
| T3 | be | platform, request side | `P/permission`, `P/apierror`, `P/actor`, `P/httpserver`, `P/ratelimit` | `backend-dev-flow`, `rbac`, `backend-testing` | E01, E04, H05, S01, S15, S20, S22, S31 | `./internal/platform/...`, see N1 | T2 |
| T4 | be | platform, data side | `P/db`, `P/audit`, `P/testkit` | `backend-database`, `backend-testing` | C08, C09, D03, D16, S02, S17, T04 | `./internal/platform/...` | T3 |
| T5 | be | jobs, wiring, contract | `P/jobs`, `apps/api/internal/app/`, `apps/api/internal/archtest/`, `apps/api/cmd/api/`, `apps/api/cmd/worker/`, `apps/api/cmd/openapi/`, `apps/api/openapi.json` | `backend-jobs`, `backend-dev-flow`, `backend-testing` | A03, A06, H07, H08, J01, J08, S06, S24 | `./internal/app/... ./internal/archtest/...`; `/health/ready` answers | T4 |
| T6 | be | migration, tables | `apps/api/migrations/`, `apps/api/internal/app/` (schema tests) | `backend-database`, `backend-testing` | D01, D02, D07, D11, D13, D16, S09, S17 | schema and policy tests: AC2, AC3 and AC36 (the constraint), a second role in one Company and a second Group role are refused (BR11), AC38 (the trigger), both policies of ADR 0022, the grants | T5 |
| T7 | be | module scaffold | `apps/api/internal/modules/company/`, `apps/api/internal/modules/employee/`, `M` module, queries, `M/internal/store/` | `backend-module`, `backend-database`, `backend-testing` | A01, A02, A04, A05, D06 | `./internal/modules/...`, `go tool sqlc diff`; see N4 | T6 |
| T8 | be | secrets | `P/sealed`, `M` password, code, token, username | `backend-auth`, `backend-testing` | S03, S25, T13 | `./internal/platform/sealed/... ./internal/modules/auth/...`: vectors of RFC 6238, AC22, AC27, an old hash, a changed row does not open | T7 |
| T9 | be | sessions, authenticator | `M` session, authenticator, rights, `P/actor`, `P/db`, `apps/api/internal/app/` | `backend-auth`, `rbac`, `backend-testing` | S01, S05, S09, S20, S31, T09 | AC9, AC10, AC16, AC17, AC37, AC38, AB1, statement count, the own-account route group | T8 |
| T10 | be | employee sign-in | `M` employee sign-in, sign-out, own session, `apps/api/openapi.json` | `backend-endpoint`, `backend-auth`, `backend-testing` | H01, S02, S15, S30, T02 | HTTP: AC1, AC3, AC8, AC15, AC23, AC24, AC36, AB7; both session answers; sign-out with a live and a dead token | T9 |
| T11 | be | HR sign-in | `M` challenge, second factor, recovery codes, `apps/api/openapi.json` | `backend-endpoint`, `backend-auth`, `backend-testing` | D12, D14, S02, S15, T02, T07 | HTTP: AC4, AC5, AC6, AC7, AC14, AC39, AB6, race on one code; new recovery codes with a right code, 422 with a wrong one, and the old codes stop | T10 |
| T12 | be | trusted device, handoff | `M` trusted device, handoff, `apps/api/openapi.json` | `backend-endpoint`, `backend-auth`, `backend-testing` | D12, S02, S05, S20, T02, T07 | HTTP: AC11, AC12, AC13, AC29, AC30, AC32, AB2, AB9, AB10; list the own devices; a removed device asks for the code again; the device of another Account is 404 | T11 |
| T13 | be | access links | `M` access link, access state, `apps/api/openapi.json` | `backend-endpoint`, `rbac`, `backend-testing` | D12, D14, S05, S09, S14, T02, T07, T10 | HTTP: AC18, AC19, AC20, AC21, AB3, AB4, AB5, AB8, AB11, void; the same operations of the Group | T12 |
| T14 | be | own account, end of access | `M` password change, end sessions, reset of the factor, close, `apps/api/openapi.json` | `backend-endpoint`, `rbac`, `backend-testing` | D03, S02, S14, S25, T02, T07 | HTTP: AC25, AC26, AC28, AC31, AC40, AB11, AB12, end the other sessions, end by HR and by the Group | T13 |
| T15 | be | cleanup job, first administrator | `M/jobs.go`, `M` bootstrap, `apps/api/cmd/bootstrap/`, `apps/api/internal/app/` | `backend-jobs`, `backend-testing` | D11, J03, J09, J12, S04 | job test with rows before and after each limit; AC41, with two runs at the same time, and a run after the last holder is gone (the test removes the row as the owner) | T14 |
| T16 | docs | docs | `docs/modules/auth/`, `docs/prd/README.md`, `docs/architecture/`, `docs/qa/`, `AGENTS.md`, `scripts/`, `.agents/skills/backend-auth/`, `.agents/skills/backend-dev-flow/`, `.agents/skills/rbac/`, `.agents/skills/frontend-auth/` | `module-documentation` | – | `bun run check:refs`; status `implemented`; the QA report exists; see N6 | T15 |

Notes:

- N1: T2 to T5 start from the tested code in the skill references. Copy it, then adapt it. `division`, `employee` with its suspend action, and
  `balance` are examples and do not ship. `pagination`, `idempotency`, and `localtime` have no user in this job, so they come with their
  first feature.
- N2: lock order for each change of an Account: the row of the system role for each change of a role and each close, then the `accounts` row, then its sessions, links, devices, and factor. No other order.
- N3: the rate limit counts the normalized name with the client address, and the address alone. The name is hashed in the Redis key (S03).
  The key uses the client address of the web server only together with its secret (ADR 0010).
- N4: `company` and `employee` have a package doc, the queries that `auth` needs, and one exported service each. No operation.
- N5: the values of BR7, BR9, BR12, BR18, and BR23 are constants of `auth` in one file, with the rule id. They are no settings yet.
- N6: T16 also sets ADR 0015 and 0022 to accepted, updates the session values of ADR 0010, removes the answered rows from `AGENTS.md` → Open
  decisions, adds the setup commands and `cmd/bootstrap` to `AGENTS.md` → Local setup, adds `cmd/bootstrap` to ADR 0006, adds BR30 to `AGENTS.md` → Open decisions as a condition of the first release, and moves the own-account route group into the skill text.
- N7: this session installs dependencies and tools before the worker starts, because those commands ask for the permission of the user.
- N11: decisions after the reports of T3 and T8. The subject of a rate limit is hashed with HMAC and `RATE_LIMIT_KEY`, because three letters
  can be tried out. A password is normalized to NFC before each check and hash (NIST SP 800-63B-4 §3.1.1.2). The web server sends `X-Client-Ip` and
  `X-Web-Server-Secret`; without the right secret, the address of the connection counts. T5 reads the keys `SEALED_KEYS`,
  `SEALED_KEY_CURRENT`, `RECOVERY_CODE_KEY`, `RATE_LIMIT_KEY`, and `WEB_SERVER_SECRET`.
- N8: each mutation writes the entry of `flow.md` → Audit, and its test reads that entry (T01).
- N9: T10 to T14 test each operation that they add with the whole matrix of T02: success, 401 without a session, 401 with the other audience,
  403 without the key, and the main 4xx. An operation of the own Account has no key, so it has the first three. A public operation has success, the
  uniform refusal, 422, 429, and 503 when Redis is down. A test over `openapi.json` fails for an operation without its row in the matrix of the module.
- N10: T0 exists because the reference checker reads a task number above 14 as an unknown rule of the T group.

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| be | claude:sonnet, one task per launch | this checkout, `feature/api-foundation-sign-in` | `apps/api/`, and in T1 the root `package.json`, `turbo.json`, `bun.lock` | `docs/`, `.agents/`, `scripts/`, `packages/` |
| be, in parallel | claude:sonnet | own Orca worktree, `<branch>-t<n>` | the paths of its task only, never `go.mod` or a file of a task that runs at the same time | the same |
| docs | this session | the same branch, T0 before T1 and T16 after T15 | the paths of T0 and T16, the ledger, the review records | `apps/` |

Parallel work (user, 2026-12-31), changed after the approval. Each group shares no file; this session merges and runs the checks again:

1. T2, T3, T8. 2. T4. 3. T5 and T6. 4. T7 and T9 in one session with two commits, then T10. 5. T11 then T12, beside T13. 6. T14, and the bootstrap part of T15. The cleanup job of T15 runs beside T10, as an own commit.

T8 does not need the module of T7: it writes its own files of the package. `.claude/settings.json` allows the work commands of the workers (user,
2026-12-31), and `scripts/dev-sql.ts` replaces `psql` for them. This session writes nothing in a checkout while a worker runs there.

## Execution Context

- Execution mode: `1`, Full execution (user, 2026-12-31)
- Session environment: `Env: local-dev · Harness: orca 1.4.327 · Session: claude:opus-5.6`
- Transport: `orca` (the executor is another agent)
- Orchestrator: this session, `claude:opus-5.6` (user: "pemegang kendali sesi ini")
- Doc author: `claude:opus-5.6`
- Doc reviewer: `codex:gpt-6-luna`, effort medium, read-only CLI (user)
- Main executor: `claude:sonnet` (user: "penulis code sonnet")
- Parallel executors: `none`, one track
- Code reviewer: `codex:gpt-6-luna`, effort medium, read-only CLI (user)
- Review cap: 5; the DESIGN and PLAN stages go on until `APPROVED` (user, 2026-12-31)
- Finish: local merge; no remote. The owner approved this merge on 2026-12-31, once every gate passes: "lanjut sampai gabung ke main ya tanpa perlu konfirmasi ke saya"
- GitHub tracking: `no`, no remote
- UAT: `n/a — no screen; the HTTP tests cover each criterion of this job. AC33 to AC35 belong to the sign-in screens`
- Team mode: `solo`
- Positions: `SA=Owner; ARC=Owner; BE=Owner; FE=n/a; QA=Owner`
- QA report: docs/qa/2026-12-31-api-foundation-sign-in.md, written by this session in T16 (operations change)
- Contract SHA: `n/a`, no frontend track
- Fork SHA: `n/a`, one track
- Base commit: `024794e`
- Environment per track (database, Redis index, API port): database `hris_core_dev`, Redis 6, tests Redis 7, API 3200

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| task | T1 | claude:sonnet | 4542b22 → 4ab4ab0 | the Verification of T1 and the end checks | 0 | report-T1.md; go build and lint config verified again by the coordinator |
| task | T2 | claude:sonnet | 59a41bb → 0f0a2b8 | the Verification of T2 and the end checks | 0 | up, down to 0, up; `hris_app` owns nothing |
| task | T3 | claude:sonnet | 59a41bb → f891411 | the Verification of T3 and the end checks | 0 | report-t3.md; read by the coordinator |
| task | T8 | claude:sonnet | 59a41bb → 3002db3 | the Verification of T8 and the end checks | 0 | report-T8.md; read by the coordinator |
| merge | T3, T8 | claude:opus-5.6 | – | vet, lint, all tests on the merged tree | 0 | incident: a worker waited for a permission; settings changed with the user |
| task | T4 | claude:sonnet | 5282e12 → 55cdca7 | the Verification of T4 and the end checks | 0 | report-T4.md; role check with BYPASSRLS and membership; read by the coordinator |
| task | T5 | claude:sonnet | 54aa872 → 2ff0ed4 | the Verification of T5 and the end checks | 0 | report-T5.md; both programs started and stopped |
| task | T6 | claude:sonnet | 2ff0ed4 → a2ac25a | the Verification of T6 and the end checks | 0 | report-t6.md; the SQL was read by the coordinator |
| merge | T6 | claude:opus-5.6 | → f0b21e6 | lint and all tests on the merged tree | 0 | 15 packages |
| task | T7 | claude:sonnet | 2fcc763 → 6e32ce2 | the Verification of T7 and the end checks | 0 | report-T7-T9.md |
| task | T9 | claude:sonnet | 6e32ce2 → 5517795 | the Verification of T9 and the end checks | 0 | report-T7-T9.md; the code was read by the coordinator. An HR session whose roles are gone reaches the own Account only: accepted |
| task | T10 | claude:sonnet | 2b464e0 → ebb7d7b | the Verification of T10 and the end checks | 0 | report-T10.md; the code was read by the coordinator. `check-backend-rules.ts` did not know the own-account group: fixed with a test |
| task | T15, cleanup | claude:sonnet | 2b464e0 → c42e97b | job tests, the real worker once | 0 | 19 broken forms failed the right test |
| merge | T15, cleanup | claude:opus-5.6 | → 5f639f0 | lint, rules, all tests with -race on the merged tree | 0 | both sides of `queries.sql` and `app.go` kept |
| task | T11 | claude:sonnet | 2d0e1fd → 18f22da | the Verification of T11 and the end checks | 0 | the code was read by the coordinator; each guard mutation failed its test. The disk was full once: the Go build cache was cleaned with the consent of the user |
| task | T12 | claude:sonnet | 930882e → 7319dcf | the Verification of T12 and the end checks | 0 | the code was read by the coordinator; each guard mutation failed its test |
| task | T13 | claude:sonnet | 2d0e1fd → 3186d84 | the Verification of T13 and the end checks | 0 | report-T13.md; the code was read by the coordinator. It ran beside T11 and T12 in an own worktree |
| merge | T11 into T13, T13 into the branch | claude:opus-5.6 | → 6bce182, → ab71077 | lint, sqlc diff, rules, auth with -race, app, archtest, employee | 0 | both sides kept; two double test helpers removed |
| task | T14 | claude:sonnet | 422750c → 30ba1c9 | the Verification of T14 and the end checks | 0 | report-T14.md; the code was read by the coordinator. It found an older 500 on two own-account operations with `X-Company-Id`; fixed in the next row |
| task | T15, first holder | claude:sonnet | 6bce182 → ba6472f | AC41 and the end checks | 0 | report-t15b.md; the code was read by the coordinator. Never run on `hris_core_dev` |
| merge | T15, first holder | claude:opus-5.6 | → 780cf60 | lint, sqlc diff, rules, auth with -race, app, archtest, cmd | 0 | one lock function for the system role instead of two |
| fix | own account with a Company | claude:sonnet | 8721344 → 09de985 | HTTP test first, then the end checks | 0 | a table test over the whole own-account group |
| gate | security | claude:opus-5.6 | 024794e..3263022 | `backend-security-review`, `govulncheck`, the real API | 0 | `docs/reviews/2026-12-31-api-foundation-sign-in-be-security.md`: S1, S2 fixed, S3 rejected |
| fix | S2 | claude:sonnet | ee73bb5 → 3263022 | HTTP test first, then the end checks | 0 | the code was read by the coordinator |
| task | T16 | claude:opus-5.6 | 09de985 → ee73bb5 | `check:refs`, `check:skills`, `check:workflow`, `check:lessons`, script tests | 0 | the QA report and the security record follow in the next commit |
| gate | code, round 1 | codex:gpt-6-luna | 28479d9 | eight read-only slices | 0 | REVISE, one medium finding: `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r1.md` |
| fix | code, round 1 | claude:sonnet | 7fc4c58 → 078f9f7 | a failing test first per finding, then the end checks | 0 | f5fc008, 3930f69, 10bbd3e, 078f9f7; read by the coordinator |
| gate | code, round 2 | codex:gpt-6-luna | 84b6b28 | read-only, the delta | 0 | APPROVED: `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r2.md` |
| gate | full gate | claude:opus-5.6 | 84b6b28 | `backend-verify` steps, one by one | 0 | lint, fmt, vet, sqlc diff, contract, rules, govulncheck; `go test -race ./...` in 18 packages; 245 script tests. `web`: n/a, no web package |
| gate | code, round 3 | codex:gpt-6-luna | 9825455 | read-only, documents only | 0 | REVISE: F1 accepted (text), F2 rejected: `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r3.md` |
| gate | code, round 4 | codex:gpt-6-luna | dce49a7 | read-only, documents only | 0 | APPROVED: `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r4.md`; `check:lessons` was red at this commit (one long sentence), fixed in the next one |
| gate | code, round 5 | codex:gpt-6-luna | 638e5e8 | read-only, documents only | 0 | APPROVED: `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r5.md` |

## Record

UAT: n/a — no screen
