# Plan: Sign-in screens

Date: 2026-12-31 · Branch: `feature/sign-in-screens` · Tier: Full
Modules: [auth](../modules/auth/README.md) · Apps: both

## Change brief

The API can sign people in, but no person can use it. This job builds both web apps with their shared packages, and the screens of
[ui.md](../modules/auth/ui.md): sign-in, code, setup, recovery codes, access link, the change between the apps
([ADR 0023](../architecture/0023-change-between-web-apps.md)), sign-out, the end of a session, a simple start page, and the installable employee app.
The API gets one field, longer recovery codes, and a command with invented data for a local database.

Rules: BR25 and BR31 to BR41. Criteria: AC33 to AC35 and AC42 to AC58. Abuse cases: AB13 to AB19. Ready: 2026-12-31, user (README → Ready).

Non-goals: the page of the own Account, HR screens for other Accounts, offline work, the navigation of the employee app, a dark theme, error reports of the
browser (ADR 0020), and a deployment.

ASSUMPTION for the start bundle: a link signs nobody in, so the person signs in with the new password.
Scope change since Ready: the page "Kode Cadangan" that makes new recovery codes (README → Clarifications, design review).

## Tasks

`E` = `.agents/skills/frontend-dev-flow/templates/example`. `M` = `apps/api/internal/modules/auth`. `H` = `apps/hr-web`. `W` = `apps/employee-web`.

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T0 | setup | workspace | root `package.json`, `bun.lock`, `turbo.json`, `eslint.config.js`, `.prettierrc.json`, `.prettierignore`, `.gitignore`, the `package.json` and `tsconfig.json` of each package and app, `.claude/settings.json`, `scripts/planned-paths.json` | `frontend-dev-flow` | FA11, FS05 | `bun install`, `bun run lint:web`, and `bun audit` run; `bun test scripts ./.agents/skills`; a dry run of `turbo` lists each variable of N12 for `dev` and `start` | – |
| T1 | be | service | `M/recovery.go` and its tests | `backend-auth`, `backend-testing` | S15 | AC55 fails first; `go -C apps/api test ./internal/modules/auth/...` | T2 |
| T2 | contract | endpoint, openapi | `M` own session, `apps/api/openapi.json` | `backend-endpoint`, `backend-testing` | H06, H07, S05, T09 | AC49 on the API fails first: with an Employee, without one, an inactive one, an inactive Company; the statement count of the read stays fixed | T0 |
| T3 | be | command | `cmd/seed` of the API and its tests; its logic beside it or in `M` | `backend-testing`, `backend-database` | S04, S28 | refuses a host that is not local, a name without the prefix `hris_core_`, and a database with an Account that it did not make; a second run changes nothing; each person signs in | T1 |
| T4 | web | contract client, shared logic | `packages/api-client/`, `packages/web-core/` | `frontend-api-client`, `frontend-auth`, `frontend-testing` | FA02, FA07, FD03, FD10, FD13, FS04, FS06, FU12 | tests fail first: errors, guards, safe redirect (AB13), session ends (AC52, AC53), switch state (AB15), device label, tab channel | T2 |
| T5 | web | components | `packages/ui/` | `frontend-ui`, `frontend-testing` | FU01, FU02, FU05, DS-C01, DS-N05, DS-T01, DS-A01, DS-A02 | contrast test of the tokens; keyboard and name tests of the password field, the box, and the dialog | T2 |
| T6 | fe-hr | app frame | `H` config, `src/start.ts`, `src/router.tsx`, `src/server/`, `src/lib/`, `src/app/__root.tsx`, `src/app/health.ts`, `src/app/bff.icon.$size.ts`, `src/components/layout/`, `test/` | `frontend-auth`, `frontend-route`, `frontend-testing` | FA07, FA10, FA15, FS02, FS07, FS08, FS13 | headers of each public page (AB19), a cross-site POST is 403, AC57, the cookie attributes from the real `Set-Cookie`; the build stays in the budget | T4, T5 |
| T7 | fe-hr | server functions, pages | `H/src/features/session/`, `H/src/app/(auth)/login/` | `frontend-auth`, `frontend-forms`, `frontend-design`, `frontend-ui` | FF01, FF05, FF06, FF09, FS01, FS02, FU11 | server tests fail first: sign-in with each `next`, code with each form, dead challenge, 401, 429, no answer, AB18; UI tests: errors, focus; `visual: /login, /login/code` at 390 and 1280 px | T6 |
| T8 | fe-hr | setup, recovery codes | `H/src/features/session/`, `H/src/app/(auth)/login/setup.tsx`, `H/src/app/(app)/recovery-codes.tsx` | `frontend-forms`, `frontend-ui`, `frontend-testing` | FD02, FF06, FS03, FS14, DS-M02, DS-M07 | AC46, AC58, a lost answer of the setup, codes in no store and no cache; the QR is drawn as an SVG path; `visual: /login/setup, /recovery-codes` | T7 |
| T9 | fe-hr | signed-in frame, end of a session | `H/src/app/(app)/`, `H/src/app/index.tsx`, `H/src/components/layout/`, `H/src/features/session/` | `frontend-route`, `frontend-ui`, `live-updates`, `frontend-auth` | FA06, FD05, FD10, FS14, DS-HR01, DS-HR02, DS-HR03, DS-HR06, S31 | AC42, AC47, AC48, AC51, AC52, AC53 as tests; a background read never moves the end; the dead cookie makes no loop (AC35); `visual: /c/$companyId, /group, /no-access` | T8 |
| T10 | fe-hr | change between the apps | `H/src/app/switch*`, `H/src/features/session/` | `frontend-auth`, `frontend-testing` | FS02, FS04, FS07 | AB14, AB15: no state, a foreign state, a used state, a wrong key; an old session ends first (AB16) | T9 |
| T11 | fe-emp | app frame, session | `W` config, `src/start.ts`, `src/router.tsx`, `src/server/`, `src/lib/`, `src/app/__root.tsx`, `src/app/health.ts`, `src/app/bff.icon.$size.ts`, `src/components/layout/`, `test/` | `frontend-auth`, `frontend-route`, `frontend-testing` | FA07, FA10, FA15, FS02, FS07, FS08, FS13 | as T6; the cookie renews with each session answer | T4, T5 |
| T12 | fe-emp | sign-in, access link, start page | `W/src/features/session/`, `W/src/features/access/`, `W/src/app/(auth)/`, `W/src/app/(app)/` | `frontend-auth`, `frontend-forms`, `frontend-design`, `frontend-ui` | FF01, FF05, FF06, FF09, FS01, FS11, FS14, DS-EMP01, DS-EMP03, DS-EMP04 | server tests fail first; AC44, AC45, AC49, AC51, AB14, both lost answers of the link; `visual: /login, /access, /` at 360 and 390 px | T11 |
| T13 | fe-emp | installable app | `W/service-worker.plugin.ts`, `W/src/sw.js`, `W/public/`, `W/src/app/manifest[.]webmanifest.ts`, `W/src/lib/`, `W/src/components/layout/` | `frontend-dev-flow` (`references/pwa.md`), `frontend-testing` | FA13, FA14, FS14, DS-EMP05, DS-EMP06, DS-EMP07 | the PWA checks of `docs/testing/browser-ui.md` on a production build; AC54 | T12 |
| T14 | fe-emp | change between the apps | `W/src/app/switch*`, `W/src/features/session/` | `frontend-auth`, `frontend-testing` | FS02, FS04, FS07 | as T10 | T13 |
| T15 | docs | docs | `docs/modules/auth/`, `docs/modules/README.md`, `docs/prd/README.md`, `docs/architecture/`, `docs/product-context.md`, `docs/DESIGN.md`, `docs/conventions/`, `docs/qa/`, `AGENTS.md`, `README.md`, `.agents/skills/` | `module-documentation` | – | `bun run check:refs`; status `implemented`; the QA report exists | T3, T10, T14 |

Notes:

- N1: **Start from the example.** Copy `E` file by file, not as a folder. The names of tests end with `.test.ts`. Remove everything about divisions.
- N2: **Versions.** T0 takes the versions of the example, checks each one again (`AGENTS.md` → Stack), and pins them. New packages beside the example: `uqr` for the QR
  drawing, `@fontsource/poppins` and `@fontsource/inter` for the fonts, and the lint tools. A worker never installs a package.
- N3: **Challenge.** The answer of a started sign-in goes into the cookie `__Host-hris-hr-challenge` as one value with `challenge`, `next`, and
  `needs_password`. The page gets only `next`, `needs_password`, and whether a device cookie exists. The device token leaves the server only toward the API.
- N4: **Session ends.** The session answer goes to the page with `expires_at`, `idle_ends_at`, and the clock of the web server at the answer. The page keeps the
  difference to its own clock and compares on a tick, on `visibilitychange`, and on `pageshow`. Before the warning it asks once with the background mark, because another
  tab can have moved the end. This changes one line of `frontend-auth`: the answer holds the ends (ADR 0019).
- N5: **One path at the end.** `endSession(reason)` clears the cache, tells the tabs, and loads `/login?reason=...&redirect=...`. A 401 of a sign-in form is not an end of a
  session: the query client looks at the code `unauthenticated` only, never at `invalid_credentials`.
- N6: **Switch.** `packages/web-core` holds the pure parts: make a state, compare it in constant time, build and read the fragment. Each app holds its cookie and its
  addresses. The receiving page is a client page: it reads `location.hash`, calls `history.replaceState`, and then posts.
- N7: **Icons and name.** `APP_NAME` and the optional `APP_ICON_DIR` come from the environment. The icon route serves four fixed file names only, else the default icon. The
  manifest of `employee-web` is a server route for the same reason.
- N8: **Seed people** (invented): Rudi, system role, no Employee; Sari, a role and an Employee in PT Contoh Satu; Rina, roles in PT Contoh Satu and PT Contoh Dua, an
  Employee of the first; Dewi, a Group role only; Budi, an Employee of PT Contoh Satu without a role. PT Contoh Tiga is inactive. The command prints the usernames
  and the one password. It runs with the owner role, sets `first_held_at`, and gives no second factor, so each HR person sees the setup.
- N9: **Sources in the browser build.** No server file reaches the browser: the build of Start and `verify-bundle.ts` check it. No source map is public.
- N10: **Parallel order.** First T0 and T2, alone. T2 ends with the contract lock (flow §6.2). Then T1, T4, and T5 run at once, and T3 follows T1. When T4 and T5 are merged,
  `fe-hr` and `fe-emp` run beside each other. Each free task starts at once (user, 2026-12-31; L002). The limit is the memory: one Go test run with `-race` at a time.
- N13: **Three workers in hr-web.** T7 (sign-in pages), T9 (signed-in frame), and T10 (change between the apps) run at once in own worktrees, because their files are apart. T9 puts its server functions, labels, and queries into own files of
  `features/session/`. The coordinator merges them before T8.
- N14: **Three workers in employee-web.** T12, T13, and T14 run at once after T11, with separate files. The coordinator puts the invitation to install on the start page after the merge.
- N11: **Shared packages after T5.** `fe-hr` and `fe-emp` do not write in `packages/`. A missing component or helper goes to the coordinator, who gives it to one of them
  and merges it into the other track.
- N12: **Environment of a web app.** `API_URL`, `WEB_SERVER_SECRET`, `APP_NAME`, `APP_ICON_DIR` (optional), `APP_ENV` (the badge of DS-HR), `HR_APP_URL`, `EMPLOYEE_APP_URL`, and
  the port. Each app has an `.env.example`. `turbo.json` passes each one. `src/server/env.ts` checks them, and T6 and T11 prove with a second value of `APP_NAME` that a built
  app reads them at its start, not at the build (AC57).

## Criteria and their proof

The UAT runs each row marked UAT in the browser on the real stack. A test or a UAT case carries the id in its name.

| Id | Task | Proof |
|---|---|---|
| AC33 | T9 | UI test of the three signs (401, visible again, back from the history); UAT with a moved session end |
| AC34 | T9 | UI test of the tab channel; UAT with three tabs |
| AC35 | T9 | server test: a dead cookie gives the sign-in page once and removes the cookie; UAT with Back |
| AC42 | T9 | server test of the guard; UAT |
| AC43 | T7 | server test: the same text for no role and for a wrong password; UAT |
| AC44, AC45 | T12 | server and UI test; UAT |
| AC46, AC58 | T8 | UI test; UAT |
| AC47, AC48 | T9 | server test of the start context; UAT for AC47 |
| AC49 | T2, T9, T12 | HTTP test of the field; UI test of each button |
| AC50 | T7, T10 | server test: `needs_password` shows the password field; UAT with a moved `password_at` |
| AC51 | T9, T12 | UI test; UAT with both apps |
| AC52, AC53 | T4, T9 | tests with a fixed clock |
| AC54 | T13 | PWA checks; UAT |
| AC55 | T1 | service test |
| AC56 | T7, T12 | UI test: the help opens, and no request leaves the page; UAT |
| AC57 | T6, T11 | server test with two names |
| AB13, AB15 | T4, T10, T14 | server tests |
| AB14 | T10, T12, T14 | UI test: the address has no fragment before the first request; UAT |
| AB16 | T9, T10, T12, T14 | server test: the old session ends first; UAT with two Accounts |
| AB17 | T9, T12, T13 | UAT: Back after the sign-out, every store of the browser |
| AB18 | T7, T8, T10, T12, T14 | server test: no answer holds a token, a challenge, or a device token |
| AB19 | T6, T11 | server test of the header on each public page |
| BR25, BR31 to BR41 | – | through their criteria above |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| setup | this session | `feature/sign-in-screens`, T0 first | the paths of T0; each later change of a `package.json` or `bun.lock` | `apps/*/src/`, `packages/*/src/`, `apps/api/` |
| contract, then be | `claude:sonnet` | `feature/sign-in-screens` | the paths of T2, then of T1 and T3 | `packages/`, the web apps, `docs/` |
| web, T5 | `claude:sonnet` | `feature/sign-in-screens-web` | `packages/ui/`, without `package.json` | the other packages, `apps/` |
| web, T4 | `claude:sonnet` | `feature/sign-in-screens-core` | `packages/api-client/`, `packages/web-core/`, without `package.json` | `packages/ui/`, `apps/` |
| fe-hr | `claude:sonnet` | `feature/sign-in-screens-hr` | `apps/hr-web/`, without `package.json` | `apps/employee-web/`, `packages/`, `apps/api/` |
| fe-emp | `claude:sonnet` | `feature/sign-in-screens-emp` | `apps/employee-web/`, without `package.json` | `apps/hr-web/`, `packages/`, `apps/api/` |
| docs | this session | `feature/sign-in-screens`, after the tracks merge | the paths of T15, the ledger, the review records | `apps/`, `packages/` |

## Execution Context

- Execution mode: `1`, Full execution (user, 2026-12-31, with the design, the plan, the extra page, the packages, and the invented data)
- Session environment: `Env: local-dev · Harness: orca 1.4.327 · Session: claude:opus-5.6`
- Transport: `orca`
- Orchestrator: this session, `claude:opus-5.6` (user: the same as the first job)
- Doc author: `claude:opus-5.6`
- Doc reviewer: `codex:gpt-6-luna`, effort medium, read-only CLI (user)
- Main executor: `claude:sonnet` (user)
- Parallel executors: `claude:sonnet` for each parallel track (user), as many as the memory allows (user, 2026-12-31)
- Code reviewer: `codex:gpt-6-luna`, effort medium, read-only CLI (user)
- Review cap: 5 for the code; the documents go on until `APPROVED` (user)
- Finish: local merge after the `ya` of the user, who tries the screens first; no remote
- GitHub tracking: `no`, no remote
- UAT: runs, in the live Orca browser with `claude:haiku`, effort high (user rule)
- Team mode: `solo`
- Positions: `SA=Owner; ARC=Owner; BE=Owner; FE=Owner; QA=Owner`
- QA report: docs/qa/2026-12-31-sign-in-screens.md, written by this session in T15
- Contract SHA: `0e01691`, amended additively by `66f7abb` (`account_id` in the employee session)
- Fork SHA: `PENDING` (after T5)
- Base commit: `5ead0a5`
- Environment per track: main checkout `hris_core_dev`, Redis 6, API 3200, web 3201 and 3202. `web` and `fe-emp` run Vitest and a build only, web port 3212. UAT:
  `hris_core_dev_uat_sign_in`, a free Redis index, API 3220, web 3221 and 3222. Tests of the API: Redis 7, one run at a time

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| task | T0 | claude:opus-5.6 | c2e79be → e0d4d8a | install, audit, lint, dry run of turbo, 245 script tests | 0 | no vulnerability in 538 packages; the web apps get no secret of the API |
| task | T2 | claude:sonnet | e0d4d8a → 0e01691 | the Verification of T2 and the end checks | 0 | report-T2.md; read by the coordinator. Contract lock |
| task | T1 | claude:sonnet | 6f0e7a5 → ff712ce | the Verification of T1 and the end checks | 0 | report-T1.md; read by the coordinator |
| task | T5 | claude:sonnet | 0b649c4 → 73e5658 | the Verification of T5 and the end checks | 0 | report-T5.md; 45 tests, each guard broken once; read by the coordinator. Visual checks follow with the first screens |
| task | T4 | claude:sonnet | 0b649c4 → 6dbaf15, 77b4050 | the Verification of T4 and the end checks | 0 | report-T4.md; 109 tests; read by the coordinator. The second commit is the shared path at the end of a session |
| merge | T4, T5 | claude:opus-5.6 | → 52731d0 | check, tests, lint of the packages | 0 | base of `fe-hr` |
| task | T6 | claude:sonnet | 52731d0 → 71616fa | the Verification of T6 and the end checks | 0 | report-T6.md; 51 tests, 24 broken guards; read by the coordinator |
| task | T3 | claude:sonnet | 897aea6 → 4261a56 | the Verification of T3 and the end checks | 0 | report-T3.md; each guard broken once; read by the coordinator. Run once on `hris_core_dev` with the consent of the user |
| task | T2, amendment | claude:sonnet | 52731d0 → 66f7abb | test first, the end checks | 0 | `account_id` in `GET /me/session`, for the tab channel (AB16) |
| fix | body font | claude:sonnet | 0a1dbdc → 5dd9951 | tests and check of `packages/ui`, one Vite build | 0 | an address for the preload; read by the coordinator |
| task | T7 | claude:sonnet | 0a1dbdc → 820bf1d | the Verification of T7 and the end checks | 0 | report-T7.md; 108 tests, 31 broken guards; read by the coordinator. Visual checks follow |
| task | T11 | claude:sonnet | d02f63c → a286559 | the Verification of T11 and the end checks | 0 | report-T11.md; 49 tests, 26 broken guards; read by the coordinator |
| task | T10 | claude:sonnet | 5dd9951 → 919d4d7 | the Verification of T10 and the end checks | 0 | report-T10.md; 90 tests, 20 broken guards; read by the coordinator |
| task | T9 | claude:sonnet | 0a1dbdc → 7cf6f75 | the Verification of T9 and the end checks | 0 | report-T9.md; 100 tests; read by the coordinator |
| merge | T7, T9, T10 | claude:opus-5.6 | → `feature/sign-in-screens-core` | no conflict; the read found two names of one tab channel | – | given to a worker, test first |
| task | T14 | claude:sonnet | bd71a7c → 3d994f5 | the Verification of T14 and the end checks | 0 | report-T14.md; 86 tests, 22 broken guards; compared line by line with T10 by the coordinator |
| task | T8 | claude:sonnet | 820bf1d → 1c5e2c5 | the Verification of T8 and the end checks | 0 | report-T8.md; 144 tests; read by the coordinator. One test of T6 ran out of time twice at a load of 94 and passed at 23 |
| task | T13 | claude:sonnet | 2ec305a → 73f8722 | the Verification of T13 and the end checks | 0 | report-T13.md; 85 tests, 38 broken guards; read by the coordinator. PWA checks in the browser follow |
| task | T12 | claude:sonnet | bd71a7c → 92014f8 | the Verification of T12 and the end checks | 0 | report-T12.md; 120 tests, 41 broken forms; read by the coordinator |
| fix | seams of the HR app | claude:sonnet | 4767192 → bdd6e52 | a failing test first with a real tab channel | 0 | one name of the tab channel; 9 broken seams caught |
| merge | T6 to T10 | claude:opus-5.6 | → 3f02063 | build, check, lint, 240 tests | 0 | all of hr-web on `feature/sign-in-screens-core` |
| fix | seams and icons | claude:sonnet | → 10ed0ab, 0b4e412 (hr), ffb89cc, 52894b4 (emp), 837a988 (ui) | tests, build, greps, bundle per app | 0 | the owner asked for icons (DS-N06); 26 broken seams caught |
| merge | all tracks | claude:opus-5.6 | → ab1b911 | build and check of both apps | 0 | no conflict |
| task | T15 | claude:opus-5.6 | ab1b911 → 9874e8c | `check:refs`, `check:skills`, `check:workflow`, `check:lessons` | 0 | the QA and UAT reports follow |
| gate | security | claude:opus-5.6 | c2e79be..9874e8c | both checklists, probes of the running servers | 0 | `docs/reviews/2026-12-31-sign-in-screens-security.md`: W1 fixed |
| gate | code review r1 | codex:gpt-6-luna | d8ab961 | eight slices at the same time | 0 | REVISE by one medium finding, rejected with evidence; three low findings fixed (`docs/reviews/2026-12-31-sign-in-screens-code-r1.md`) |
| fix | text sizes and first browser run | claude:sonnet | d8ab961 → 3a19fb5, d3c5816 | tests, build, greps, bundle per app | 0 | the owner asked for larger text on the phone |
| fix | brand frame | claude:sonnet | 43c82c9, d85f413, 13d17a8 (ui, hr), 55aafad (emp) | tests, build, greps, bundle per app | 0 | the owner rejected the first look and chose design B |
| gate | Go tests of the final API code | claude:opus-5.6 | 682d115 | `go test -race ./...`, `golangci-lint`, `sqlc diff`, `govulncheck` | 0 | 19 packages; the API code did not change after it |
| gate | code review r2 | codex:gpt-6-luna | 7b05f8a | two slices | 0 | APPROVED; one low finding fixed, one kept as a known limit |
| fix | username from the words of the name (BR21) | claude:sonnet | 7016832, 4f29c60, c0f6349, 74a2591 | tests of auth, seed, bootstrap, hr-web; golangci-lint | 0 | the owner's rule: Budi BUD, Budi Santo BUS. The change of a username is BR42, next job |
| fix | shared error, focus ring, offline page | claude:sonnet | fd547c2, d93c583, 5c8ef54 | lint, check, tests, build, greps, bundle | 0 | findings of the review and the browser runs |
| gate | UAT 7a, 7b | claude:haiku | 9874e8c to 6a058cf | `docs/uat/2026-12-31-sign-in-screens.md` | 0 | passed; the sign-off of the owner is open |
| gate | code review r3 | codex:gpt-6-luna | 6a058cf | two slices | 0 | APPROVED, no finding |
| fix | stronger passwords and the meter (BR16, BR43) | claude:sonnet | e73f33f, e9da73a (be), a6e566e, fc91e7f, b4c1e9b, 587c563, 179ff32 (fe) | tests, lint, build | 0 | the owner chose rules about character kinds |
| gate | code review r4 | codex:gpt-6-luna | d1237fe | two slices | 0 | REVISE: one medium finding, fixed in e9da73a |
| gate | code review r5 | codex:gpt-6-luna | 508cf31 | two slices | 0 | web APPROVED; the finding of the API is an accepted low risk |
| gate | full gate of the final code | claude:opus-5.6 | 508cf31 | API: `go test -race` of 19 packages (the test of 100 sign-ins at once ran alone, all others together), `golangci-lint`, `sqlc diff`, contract. Web: 713 tests, check, build, lint, greps, bundle. Scripts: 249 tests and every `check:*` | 0 | only docs changed after it |

## Record

UAT: ok, owner, 2026-12-31 (`docs/uat/2026-12-31-sign-in-screens.md`)
