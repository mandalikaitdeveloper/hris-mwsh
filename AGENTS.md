# AGENTS.md

Entry point for every coding agent in this repo (Claude Code, Codex, OpenCode, Antigravity,
Cursor). This file is the source of truth. `CLAUDE.md` imports it and adds Claude notes.
`GEMINI.md` adds Antigravity notes through `.gemini/settings.json`.

## Boot sequence

Do these steps in order before your first edit.

1. Load `start-feature` with your skill tool. Without one, read `.agents/skills/start-feature/SKILL.md`.
2. State the environment, the job type, the branch, the entry skill, and the tier (`start-feature` step 0).
3. On `dev` or on a branch without a job prefix, create the branch first.
4. Until the user approves the plan, write only to the planning paths (Workflow → Plan gate).
5. If no rule covers a step, stop and ask the user. Do not invent a rule.

## Project

HRIS is a human resource information system for one group with several companies
(`docs/product-context.md`). Turborepo monorepo. **Go backend** `apps/api` (`net/http` + Huma + `pgx` + `sqlc`):
a **modular monolith organized by feature**. **Two TanStack Start apps**, each a **BFF**, so only its
server code calls the API: `apps/hr-web` for HR management and `apps/employee-web` for employees (PWA first,
attendance first; native Android, then iOS, come later) (ADR 0005). The contract flows one way:
Go DTO → `apps/api/openapi.json` → `packages/api-client` (generated TS) → the web apps.

**State on 2027-01-02.** Built: `apps/api` with the platform and the modules `auth`, `company`, `organization`, and `location` (`docs/modules/`), the shared packages, and both
web apps with their frame and the feature `session`; `hr-web` also has `company`, `organization`, `location`, and `account`. For a layer that no feature shows yet, copy the pattern of the skill. `scripts/planned-paths.json` lists planned paths.

## Communication rules

Apply to every reply in this repo.

1. Do not open with agreement or praise. Name a weakness, gap, or risky assumption in the first
   sentence. If the idea is solid, say so in one line. Never invent objections.
2. Label confidence on important claims: **[Certain]**, **[Likely]**, **[Guessing]**. If most
   of an answer is a guess, say so first.
3. No filler: "Great question", "You're absolutely right", "That makes sense".
4. When the user is wrong: "I disagree because [reason]. Here is what I will do instead:
   [alternative]. The risk of your approach is [specific impact]."
5. Lead with the uncomfortable truth.
6. No introduction paragraph. Start with the most useful thing.
7. When the user pushes back, keep your position unless they give a new fact or your claim
   was labeled [Guessing].
8. Ask every question and every approval through the selectable question tool (Claude Code:
   `AskUserQuestion`), so the user picks an answer and gets a notification. The recommended
   option comes first. Put the facts for the choice in the message or the document before the dialog.
   Use plain chat only when the agent has no such tool.

**Precedence:** this file and the files it names override generic personal agent instructions
(for example a TypeScript module SOP, CHANGELOG, or TODO rules). This repo has no CHANGELOG or
TODO file; module docs and plans replace them.

**Language:** reply to the user in Indonesian. Write code, identifiers, code comments, docs,
skills, OpenAPI descriptions, commit messages, and PR text in English.

## Writing standard (simplified ASD-STE100)

For docs, specs, plans, skills, code comments, OpenAPI descriptions, commits, and PRs
(full form: `docs/conventions/writing-standard.md`):
- Procedural sentence: max 20 words. Descriptive sentence: max 25 words.
- One instruction per sentence. Command form, active voice.
- One term for one meaning. Use the names from the code.
- Before you change a rule, grep its id and key phrase in `.agents`, `AGENTS.md`,
  `docs/conventions`, `docs/testing`, and `docs/modules`. Fix every hit in one commit.
  Grep a renamed UI word as a whole word.
- Do not rewrite code, identifiers, generated files, or approved historical records.

## Coding guidelines

1. **Think before coding.** State assumptions. Name each reading of an unclear request. If
   something is unclear, stop and ask.
2. **Discover first** (`docs/conventions/discovery.md`): CodeGraph for the code, sourced research
   for business rules and libraries, memory as a hint only. Lead with a supported recommendation.
3. **Reuse before you write (DRY).** Use an existing primitive from `apps/api/internal/platform/`,
   `packages/ui`, or `packages/web-core`. A pattern that appears a second time moves into the
   shared place; one use stays local (`docs/conventions/discovery.md` §4).
4. **Readable code.** Names use the domain terms of `docs/product-context.md`. One responsibility
   per function and file. Follow each library's official guidance at the version in Stack.
5. **Simplicity first.** Minimum code. No speculative features, single-use abstractions, or
   configurability nobody asked for.
6. **Surgical changes.** Touch only what the task needs. Match the existing style. Do not
   refactor unrelated code; mention dead code instead of deleting it. Remove only what your own
   change made unused.
7. **Goal-driven execution.** Turn the task into checks ("fix the bug" → failing test, then
   pass). For multi-step work, write a short plan with a verify step per line.
8. **Scratch stays out of the package.** Probes, script fixtures, and temporary output go to
   `/tmp/<topic>/` or `.design-board/`, never under `apps/`, `packages/`, `docs/`, or
   `.agents/`. Never run a recursive delete on those paths (`docs/ai-development-flow.md` §8.1).
9. **This repo is self-contained.** (Exception: the `SOURCE.md` of a vendored skill.) Never name, cite, copy from, or compare with another
   repository of the owner. This holds in replies, docs, plans, reviews, and lessons. The
   sources are this repo, its docs, and the library docs. A reference to another repo widens
   the context and invites invented facts.
10. **Clean up at the end.** After the merge, remove the branch worktrees, the scratch in
   `/tmp/<topic>/`, and the stale build caches (`branch-finish` §7).

## Monorepo orientation

- **Bun** is the JS package manager and runtime (`bun install`, `bun run`, `bunx`). Never npm,
  yarn, pnpm, or node. The **Go toolchain** builds the API; Turbo wraps it through `apps/api/package.json`.
- `apps/api` (`@hris/api`) — binaries `api`, `worker`, `migrate`, `openapi`, `seed` in `cmd/`.
- `apps/hr-web` (`@hris/hr-web`) — HR BFF, port 3201, cookie `__Host-hris-hr-session`, calls `/hr/*`.
- `apps/employee-web` (`@hris/employee-web`) — employee BFF and PWA, port 3202, cookie `__Host-hris-employee-session`, calls `/me/*`.
- `packages/ui` (`@hris/ui`) — components, form fields, `DataTable`, design tokens.
- `packages/web-core` (`@hris/web-core`) — BFF logic that knows no app identity.
- `packages/api-client` (`@hris/api-client`) — generated `schema.d.ts` and `operations.ts` (gitignored, never edit) + `index.ts`.
- Each app owns its session, navigation, shell, and routes. An app never imports another app.

```
apps/api/internal/platform/          # permission, audit, db, jobs, idempotency, pagination, ratelimit, report, apierror, testkit
apps/api/internal/modules/<feature>/ # module, routes, handlers_hr, handlers_me, service, repository, dto, errors, jobs,
                                     #   queries.sql, internal/store (sqlc), tests (ADR 0006)
apps/api/internal/app/               # wiring of all modules
apps/api/migrations/                 # goose
apps/<app>/src/app/                  # thin file routes
apps/<app>/src/features/<feature>/   # schema, labels, server, functions, queries, components/ (ADR 0007)
apps/<app>/src/components/layout/    # shell and navigation of the app
apps/<app>/src/server/               # session, env, thin wrappers of @hris/web-core
```

## Stack (versions checked 2026-12-30)

| Part | Choice |
|---|---|
| Toolchain | Go 1.27, Bun 1.4, Turborepo 2 |
| HTTP and OpenAPI | `net/http` `ServeMux` + `huma/v2` 2.41 (`humago` adapter) |
| DB | PostgreSQL 18, `pgx/v5` 5.14, `sqlc` 1.32, `goose/v3` 3.30 |
| Background jobs | `river` 0.51 on PostgreSQL (ADR 0003) |
| Cache | Redis 8 + `go-redis/v9`, for rate limits and short signals only |
| Logs | `log/slog` |
| Auth | Opaque session token, Argon2id (`golang.org/x/crypto`) (ADR 0010) |
| Go lint and audit | `golangci-lint` 2.16, `govulncheck` |
| Go tests | `testing` + `testify`, real PostgreSQL |
| Frontend | TanStack Start 1.170, TanStack Router 1.172, React 19, Vite 8 |
| TypeScript | TS 7 in the web apps; TS 6 only for tools that need its API |
| FE data | TanStack Query 5 through server functions; URL for list state (ADR 0007) |
| FE contract | `openapi-typescript` 7 + `openapi-fetch` (server code only) |
| FE forms | React Hook Form 7 + Zod 4 |
| FE UI | shadcn/ui on Radix, Tailwind 4, TanStack Table 9, Sonner, Lucide |
| FE lint and tests | ESLint 10, Prettier 3, Vitest 5, Testing Library, live Orca browser or Playwright for UAT |

Check the version again in the job that installs a library. The table then follows the lockfile.

## Workflow

`docs/ai-development-flow.md` is the lifecycle authority. This repo does not use the
`superpowers` plugin.

**Plan gate (flow §5).** Before the user approves the plan, write only the planning artifacts:
`docs/plans/`, `docs/modules/`, `docs/architecture/`, `docs/reviews/`, `docs/lessons/`, the PRD status row, `.design-board/`, and
`/tmp/<topic>/`. Every other path waits for the approval, on every tier.

**Executor rule (flow §5).** Ask each track's executor as a choice, once per plan; no
default. Any `PENDING` one blocks execution.

**Environment first.** Before the job line, state `Env: <local-dev | vps> · Harness: <orca | cli>`
(flow §2.0a). Under the `orca` harness, Orca starts every other agent, worktree, and dev server;
never a background agent CLI. Each dispatch starts a fresh agent session.

**Job type first.** Before any edit, run `start-feature` step 0 and say the job type in one line:
`feature`, `bugfix`, `hotfix` (from `dev`), `refactor`, `chore`, or `docs`. The branch prefix
is the job type (`feature/`, `bugfix/`, ...). The current branch prefix wins. A `bugfix` or
`refactor` that hits a Standard trigger escalates its tier, not its branch. Entry skill, roster,
and reviewer rules per job: flow §2.0.

### Fast path

A small, reversible change inside one module. It has **none** of these triggers:
- migration, new endpoint, new permission, or auth change;
- contract change: any `openapi.json` diff;
- transaction or data-integrity change, cross-module behavior, or destructive operation;
- unclear business rule, or a bug with an unknown root cause.

Write the plan mini first (`feature-plan/templates/plan-mini.md`): brief, design of at most 10
lines, 1–3 tasks. Render it on the design board. Then ask the Plan stop: the user approves
the plan mini and chooses `Main executor` (flow §5). Then change the code, add or adjust its
test, and run `backend-verify` (or `frontend-verify` for a web app or `packages/`). No module docs, no doc review, no mode question. Frontend triggers: `frontend-dev-flow`.

### Standard and Full path

Standard: one track and one module. Full: anything bigger (flow §2). Read
`docs/product-context.md` before product-domain work. Before UI work, read `docs/DESIGN.md` and
load `frontend-design`.

1. `start-feature`: job type, branch, run shape, roster, GitHub tracking (with a remote only). Never commit to `dev`, `staging`, or `main`.
   Parallel agents use separate worktrees. A builder never reviews its own code.
2. `feature-discovery`: sourced research, rules and examples, question rounds until the
   coverage list is `Clear`, then the Ready stop. The user decides the business rules.
3. `feature-design` writes `docs/modules/<module>/`: the complete folder on Full, the delta of
   the touched files on Standard.
4. `feature-plan` writes `docs/plans/YYYY-MM-DD-<topic>.md`. Every task has `REQUIRED SKILL`,
   rule IDs, and `Verification`. Backend contract tasks come before the frontend tasks.
5. Doc review (Full: DESIGN, then PLAN; Standard: one DESIGN+PLAN), then the design board.
6. Start bundle, the second user stop: approve the design and the plan, choose the mode
   ("1 = Full execution, 2 = Step-by-step"). A missing mode or a `PENDING` roster field blocks
   execution (flow §5). No code before this stop (flow §5 → Plan gate).
7. Build layer by layer; `feature-context-load` once per track; on Full with a frontend track
   the contract lock comes first (flow §6.2).
8. Gates: `backend-security-review` / `frontend-security-review` in the building session, then
   the code review by another model family, once per complete track (flow §7). Gates stop only
   for a flow §5 blocker.
   Then UAT for a user-visible change: scripted cases, an exploratory subagent, and
   the user's sign-off (`docs/testing/browser-ui.md` → UAT phase, ADR 0012).
9. `branch-finish`: the full gate once, then the local merge path. Push and PR only when a remote exists.
10. The end stop: the user approves the merge into `dev` after `POLICY.md` → Merge rule (ADR 0013, 0026).

**Release** (ADR 0026): `bun scripts/release.ts staging`, then `bun scripts/release.ts main`. The user approves each `--push`.
Never merge `dev` into `staging` or `main`.

Explicit user instructions to skip the module docs or the plan win; do not recreate them.
`feature-execute` and `feature-context-load` need a plan.

### Prompt templates

| File | Use when |
|---|---|
| `.agents/prompt-brainstorming.md` | Design or plan with one agent. No mode question before the plan is approved |
| `.agents/prompt-execution.md` | Executing an approved plan. The mode is required |
| `.agents/prompt-review.md` | Reviewing another agent's docs, plan, or code (read-only, other model family). Never your own code |
| `.agents/prompt-pipeline.md` | Running a change end to end with several agents (`orchestrator`) |
| `.agents/prompt-uat-explore.md` | The 7b exploratory UAT run: a new subagent, no diff. The live Orca browser under the `orca` harness, else Playwright MCP |

## Backend rules (summary)

Binding catalog: `.agents/skills/backend-dev-flow/references/rules.md` (IDs G, C, A, E, D, H, S, T, J).

- One feature = one folder in `internal/modules/`; other modules use only its exported service (A01–A03).
- handler → service → repository; thin handlers; SQL only in `queries.sql` and `repository.go` (A04, A05).
- No `panic`, no ignored `error`, no `fmt.Println`, no lossy integer conversion outside tests (G01–G06).
- `context.Context` is the first parameter of every call that waits. A goroutine has an owner and an end (C01–C09).
- A session has one audience; an `hr` token is 401 on `/me/*` and the reverse (S20, ADR 0010).
- Every `/hr/*` operation declares and checks one permission key (S01). A `/me/*` operation takes the person from
  the session and reaches only the own rows (S05). One key finishes one task (S27, `rbac`).
- Every mutation writes an audit entry in the same transaction (S02, D03).
- Parameterized SQL; sort columns from a fixed list; no queries in loops (D04, D05, D09).
- Company data: the query filters by the checked Company, and the transaction runs in `db.InCompany`. Another
  Company answers 404 (S09, D16, ADR 0009). A Group operation needs its own key (ADR 0008).
- A job caused by a data change uses `InsertTx` in that transaction. Handlers are idempotent (J01–J03).
- The server computes status, money, balances, and owner fields. A submit that changes them needs an
  `Idempotency-Key` (S10, S11).
- A state change is one conditional UPDATE or a locked check-then-act, backed by DB constraints (D12–D14).
- No audit row, log line, or URL holds personal data values (S03, S28, `docs/conventions/privacy.md`).
- Tests use real PostgreSQL. Each operation tests 401, and 403 when it checks a key. Company data tests isolation
  (T02, T04, T10). Status and balance changes test races and repeats (T07–T11).
- A source file holds at most 500 lines without tests (G16).

## Frontend rules (summary)

Binding catalog: `.agents/skills/frontend-dev-flow/references/rules.md` (IDs FA, FT, FD, FF, FU, FS, FQ).

- BFF: only server code reaches the API. The browser never holds a token (FA02, FS02).
- The browser enters the server through a server function. Its guard checks the session and the operation first, then
  its input is validated (FS01, FS12). A route guard and a hidden button are UX only.
- A server route is the only exception: a stream, a file download, or a health check (FA10).
- Feature code in `src/features/<feature>/`; thin routes (FA01).
- One owner per value: server data in TanStack Query, list state and active context in the URL, form values in
  React Hook Form (ADR 0007).
- One `QueryClient` per request on the server. No request or user data in a module (FA07). In `hr-web`, query keys
  carry the active context (FA06).
- No business rule in a BFF: a native app calls `/me/*` without it (ADR 0005).
- The service worker of `employee-web` stores static files and an offline page only, never an API answer or
  personal data (`frontend-dev-flow/references/pwa.md`).
- DTO types come from `@hris/api-client`; form schemas `satisfies` them (FT02, FF02).
- API errors become a field error, a form message, or a generic text (FD03, FF06, FS06).
- No `useEffect` to derive or fetch (FT05).
- Components from `@hris/ui` and semantic tokens only; `docs/DESIGN.md` owns the UI rules (FU01, FU02).
- Every edit sends its `version`. An open form shows a banner when its record changed elsewhere (FD11, D12).
- After a mutation, invalidate only the related keys (FD10). Clear the cache on sign-out, session end, and account
  change (FD05).
- Names, identity numbers, and salaries never go into a URL or a log (FS11).

## Docs

| File | Owns |
|---|---|
| `docs/ai-development-flow.md` | Lifecycle: tiers, phases → skills, mode, parallel work, contract lock, evidence |
| `docs/product-context.md` | Product identity, vocabulary, Company and app invariants |
| `docs/prd/README.md` | Feature list with status. The owner fills it |
| `docs/team.md`, `docs/qa/` | Team mode, the positions SA, ARC, BE, FE, QA, and their hand-offs; QA reports |
| `docs/architecture/` | Architecture decision records |
| `docs/DESIGN.md` | Layout, UI rules, and visual tokens |
| `docs/conventions/` | `writing-standard.md`, `testing-policy.md`, `discovery.md`, `operations.md`, `privacy.md` |
| `docs/testing/` | Verification playbooks: API, browser and UAT, CI, k6 |
| `docs/modules/<module>/` | Permanent module docs: PRD-lite, data, flows, API, UI |
| `docs/plans/` | One plan per change: tasks, ownership, execution context, ledger |
| `docs/reviews/` | Review records and security evidence |
| `docs/lessons/` | Lessons from agent mistakes: one rule each, with an index and a checker |
| `docs/uat/` | UAT records and the case template (ADR 0012) |

## Testing policy

Owner: `docs/conventions/testing-policy.md`. Recipes: `docs/testing/README.md`.

- Backend services and operations, frontend logic, and every bug fix are test-first.
- Presentation-only UI needs visual evidence, not a new test. A browser check uses the live Orca browser under
  the `orca` harness, always run by a Claude Haiku subagent with effort `high`, else Playwright. It runs without a question,
  except an E2E write to a non-`_uat_` database (FQ06).
- Per task, run only the tests of the module or feature under change. The full gate runs once
  on the final code, in `branch-finish` or O7.
- Documentation-only or skill-only changes run no build or app tests; the merge needs the
  checks of Definition of done (docs, skills, scripts).
- Never skip or weaken a test or a lint to get green.

## Definition of done (backend)

All green, from the repo root, with output seen in this session. The full gate runs once on the final code:

```bash
(cd apps/api && golangci-lint run ./... && golangci-lint fmt --diff)
go -C apps/api test -race ./...
(cd apps/api && go tool sqlc diff)                # generated queries match queries.sql
(cd apps/api && govulncheck ./...)                # when dependencies changed
bun turbo run openapi --filter=@hris/api          # when the contract changed; commit openapi.json
bun turbo run check --filter=...@hris/api         # frontend still compiles against the contract
```

If a step cannot run (tool missing, PostgreSQL down), say which step and why. Do not call the work done.

## Definition of done (frontend)

```bash
bun turbo run build --filter=@hris/api-client     # when openapi.json changed
bun run lint:web                                  # Prettier and ESLint
bun turbo run check test build --filter=./packages/* --filter=./apps/*-web
bun .agents/skills/frontend-verify/scripts/verify-greps.ts
bun .agents/skills/frontend-verify/scripts/verify-bundle.ts   # after the build: secrets and size
bun audit                                         # when dependencies changed
```

## Definition of done (docs, skills, scripts)

```bash
bun run check:refs && bun run check:workflow && bun run check:skills && bun run check:lessons
bun test scripts ./.agents/skills
```

## Local setup

No Docker (ADR 0002). PostgreSQL and Redis run on the host and are shared with other projects.

| Service | Local value |
|---|---|
| PostgreSQL 18 | Database `hris_core_dev`. Tests create `hris_core_test_*`, so the role needs `CREATEDB` |
| Redis 8 | Index 6 for development (`REDIS_URL`), index 7 for tests (`REDIS_TEST_URL`) |
| File storage | MinIO on `127.0.0.1:9000`, bucket `hris-core-dev`; optional: without it only the logo is off (ADR 0024) |
| API | `127.0.0.1:3200` |
| HR web | `http://localhost:3201` |
| Employee web | `http://localhost:3202` |

The API, the worker, and the tests run as the role `hris_app` (ADR 0009). The databases `hris`, `hris_dev`, and
`hris_test` on this machine belong to other work: never touch them. Set up the API once:

```bash
cp apps/api/.env.example apps/api/.env             # fill it; each secret is explained in the file
psql -d postgres -c "CREATE ROLE hris_app LOGIN PASSWORD '<password>'" -c "CREATE DATABASE hris_core_dev"
cd apps/api && set -a && . ./.env && set +a        # each program and the tests read the environment
go run ./cmd/migrate && go run ./cmd/api           # the worker: go run ./cmd/worker
```

The web apps: `cp apps/<app>/.env.example apps/<app>/.env`, fill `WEB_SERVER_SECRET` with the value of the API, then `bun install` and
`bun turbo run dev --filter=@hris/<app>`. `go run ./cmd/seed` fills the local database with invented people and prints how to sign in; `-reset-access` gives them the
first password again.

`cmd/bootstrap -name "<full name>"` makes the first Account, once per database. Only the owner of the product runs it. Read the data of
`hris_core_dev` with `bun scripts/dev-sql.ts "SELECT …"`.

## Skills

`.agents/skills/` is canonical; `.claude/skills` is a symlink. Edit skills only there, in
English. Keep each `SKILL.md` short; details go to `references/` or `templates/`. Keep each description at most
1024 characters and all descriptions at most 11000 characters. Put the key use case first.

- **Process:** `start-feature` (always first), `feature-discovery`, `feature-design`,
  `module-documentation`, `design-board`, `feature-plan`, `feature-context-load`,
  `feature-execute`, `orchestrator`, `bug-fix`, `branch-finish`, `github-tracking` (only with a remote),
  `lessons-learned`.
- **Backend:** `backend-dev-flow` (always first), `backend-module`, `backend-endpoint`,
  `backend-database`, `backend-auth`, `backend-jobs`, `backend-testing`,
  `backend-security-review`, `backend-code-review`, `backend-verify`.
- **Frontend:** `frontend-dev-flow` (always first), `frontend-api-client`, `frontend-route`,
  `frontend-forms`, `frontend-ui`, `frontend-design`, `sap-fiori` (only for a UX question that the others leave open), `frontend-auth`, `frontend-testing`,
  `frontend-security-review`, `frontend-code-review`, `frontend-verify`.
- **Backend and frontend together:** `rbac`, `live-updates`, `import-pipeline`, `export-csv`, `print-report`, `file-upload`.

The security and code review gates record their findings and continue; they stop only for a
flow §5 blocker.

## Open decisions

These block the parts that depend on them. Ask the user; do not choose silently.

| Decision | Blocks |
|---|---|
| The list of modules and their order | `docs/prd/README.md` and every module design |
| Who gives and takes the system role, and the recovery of a locked holder (BR30, `docs/modules/auth/README.md`) | The first release |
| Offline clock-in, location check, photo or biometrics, device binding, push notifications | Attendance in `employee-web` |
| Native technology, and the test that the PWA succeeded | The native Android app |
| The source of the time zone: Company or work location (ADR 0014) | Attendance, schedules, each rule about a day |
| Column encryption, and the record of who read a value (ADR 0016, 0017) | The first identity number, bank account, or salary |
| The telemetry tool (ADR 0018) | The first deploy |
| The probe of the file storage against IDCloudHost, with its bucket and CORS rule (ADR 0024) | The first deploy |
| Deployment target, and the start of a `hotfix` (ADR 0026) | The first deploy and `docs/testing/ci.md` |
| Loading mode of each new list screen: `paged` (default), `infinite`, or `infinite-virtual` | That screen; record the answer in `ui.md` |

## Lessons learned

- Before a task that changes code, run `bun docs/lessons/lessons.mjs find <keywords>`. Read every hit.
- After a mistake that will likely repeat, record a lesson with the `lessons-learned` skill. Skip one-offs.
- End every report with `Lessons: L0NN | none — <reason>`. If you recorded one, run `bun run check:lessons` first.
