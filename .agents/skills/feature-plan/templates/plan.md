# Plan: <topic>

Date: YYYY-MM-DD · Branch: `<prefix>/<name>` (flow §2.0) · Tier: Standard | Full
Modules: [<module>](../modules/<module>/README.md) · Apps: `hr-web` | `employee-web` | both | `-`

## Change brief

<5–10 lines: what changes, why, links to module doc sections, non-goals. Standard tier: link the module docs delta or
the ADR. Link the `Ready` line and list each `ASSUMPTION` row from `Clarifications`; the start bundle shows them.>

## Tasks

The rows are an example. `<app>` is `hr-web` or `employee-web`.

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | contract | migration | `apps/api/migrations/<version>_<name>.sql` | `backend-database` | D01, D11, D13, D16 | migrate the worktree database, then the schema tests | – |
| T2 | contract | module, first operations | `apps/api/internal/modules/<module>/`, `apps/api/internal/app/`, `apps/api/internal/platform/permission/` | `backend-module`, `backend-auth`, `rbac`, `backend-testing` | A01, A04, H01, S01, S02, S09 | `go -C apps/api test ./internal/modules/<module>/...` (fails first) | T1 |
| T3 | contract | openapi | `apps/api/openapi.json` | `frontend-api-client` | H06, H07 | `bun turbo run openapi --filter=@hris/api` and `bun turbo run build --filter=@hris/api-client` | T2 |
| T4 | be | service | `apps/api/internal/modules/<module>/` | `backend-database`, `backend-testing` | A05, D03, D12, S02 | `go -C apps/api test ./internal/modules/<module>/...` (fails first) | T3 |
| T5 | fe | server functions, queries | `apps/<app>/src/features/<module>/` | `frontend-api-client`, `frontend-testing` | FA02, FT02, FS01, FS12 | the feature tests (fails first; `frontend-testing` → Commands) | T3 |
| T6 | fe | route, ui | `apps/<app>/src/app/`, `apps/<app>/src/features/<module>/components/` | `frontend-route`, `frontend-ui` | FA01, FD04, FU01 | `visual: <screen>`, for `employee-web` at 390 px | T5 |
| T7 | docs | docs | `docs/modules/<module>/`, `docs/prd/README.md` | `module-documentation` | – | links resolve; status `implemented`; runs before the last CODE review | T4, T6 |

Notes (only decisions a skill template cannot show):
- N1: <decision>

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract | <agent:model, or the position holder in team mode> | `<branch>` | migrations, the module folder, `internal/app/`, the permission registry, `apps/api/openapi.json` | `apps/<app>/`, `packages/` |
| be | <owner> | `<branch>-be` | `apps/api/internal/modules/<module>/` | the web apps, `packages/` |
| fe | <owner> | `<branch>-fe` | `apps/<app>/src/features/<module>/`, the routes of the module in `apps/<app>/src/app/` | `apps/api/`, the other web app; `packages/ui/` and `packages/web-core/` unless a task names them |
| docs | plan owner (inline session or orchestrator) | `<branch>`, after the tracks merge | `docs/modules/<module>/`, `docs/prd/README.md`, the plan's ledger | `apps/`, `packages/` |

## Execution Context

- Execution mode: `PENDING`
- Session environment: `PENDING` (`Env: <local-dev | vps> · Harness: <orca x.y | cli> · Session: <agent:model>`,
  flow §2.0a)
- Transport: `PENDING` (`inline` | `cli` | `orca`; another agent under the `orca` harness is `orca`)
- Orchestrator: `PENDING`
- Doc author: `PENDING`
- Doc reviewer: `PENDING`
- Main executor (contract, or the only track): `PENDING` (the user's choice; flow §5)
- Parallel executors (one per other track; `none` only as the user's answer): `PENDING`
- Code reviewer: `PENDING`
- Review cap: `PENDING`
- Finish: `PENDING`
- GitHub tracking: `PENDING` (`yes` | `no`; `no` without a remote)
- UAT: `PENDING` (`runs` | `n/a — <reason>`; runs without a question when a screen changes)
- Team mode: `PENDING` (`solo` | `team`, from `docs/team.md`)
- Positions: `PENDING` (`SA=..; ARC=..; BE=..; FE=..; QA=..`; `n/a` for a position the job does not need)
- QA report: `PENDING` (`docs/qa/<file>.md` | `n/a — <reason>`, `docs/qa/README.md`)
- Contract SHA: `PENDING` (or `n/a` without a contract lock)
- Fork SHA (track worktrees start here): `PENDING`
- Base commit: `PENDING`
- Environment per track (database, Redis index, API port, web port per app): `PENDING`

## GitHub

Only when `GitHub tracking: yes`. Filled by `github-tracking` after the approval. Delete this section otherwise.

- Milestone: `PENDING`
- Issues: `PENDING`

## Ledger

Format and writer: `docs/ai-development-flow.md` §7. One row per task, launch, and stage; one row per review loop,
written when it ends.

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|

## Record

UAT: <`docs/uat/<date>-<topic>.md` | n/a — <reason> | skipped — user said no>
UAT sign-off: <UAT ok | revisi …>, YYYY-MM-DD (only after a UAT run)
