---
name: feature-context-load
description: 'Load the module docs, plan tasks, contract, a neighbor module, and rules before coding a feature track. Use at the start of every track and for every fresh agent that takes a plan task. Needs a Standard or Full plan; not for the Fast tier.'
---

# Feature Context Load (Primer)

Load the real project artifacts before you write code for a feature. This reduces invented patterns and gives every
parallel agent the same starting context. It works for the backend (BE) and the frontend (FE) track.

## Input

`<feature>` is the module name, for example `employee`. The backend module and the frontend feature folder use the
same name. For FE, `<app>` is `hr-web` or `employee-web`: the plan names it. An optional `<neighbor>` names the
reference module.

| Path in the task | Track |
|---|---|
| `apps/api/internal/modules/<feature>/` | BE |
| `apps/<app>/src/features/<feature>/`, or the routes of the feature | FE |

## Steps

1. **Find the module docs and the plan.**
   - Read `docs/modules/<feature>/`: the README first, then `data.md` and `api.md` for BE, `api.md` and `ui.md` for
     FE, and `flow.md` for both. The `Business rules`, `Acceptance criteria`, and `Clarifications` are the user's
     decisions. Build to them, and stop on a conflict (flow §5).
   - Read the plan in `docs/plans/`. Extract the tasks of this track, their `REQUIRED SKILL`, their `Verification`,
     and the `Execution Context`.
   - Run `bun docs/lessons/lessons.mjs find <module> <layer>` and read each hit.
   - Read `docs/product-context.md`. If the work depends on an open decision (`AGENTS.md`), stop and ask.

2. **Extract the contract.**
   - **BE:** read the migrations in `apps/api/migrations/` that create or change the tables of the feature. Quote the
     table definitions and policies. If the module exists, quote `dto.go` and its permission keys.
   - **FE:** read `apps/api/openapi.json`. Quote the paths of the feature (method, path, `x-permission`, query, body,
     responses, errors) and the DTO names. `hr-web` uses `/hr/*` only; `employee-web` uses `/me/*` only.

3. **Pick a neighbor reference.**
   - List the existing modules: `ls apps/api/internal/modules/` (BE) or `ls apps/<app>/src/features/` (FE).
   - Choose by shape, not by name: similar layers and similar actions (create and edit, approve, archive, import).
   - If more than one fits, a user session offers 2–3 candidates and asks. A pipeline worker picks the closest one and
     writes the reason in the output.
   - Without a module, write "No neighbor — first module". Use the templates of `backend-module` or the patterns of
     `frontend-dev-flow`.
   - Quote signatures and key patterns only. **BE:** `module.go`, `routes.go`, `handlers_hr.go` or `handlers_me.go`,
     `service.go`, `repository.go`, `queries.sql`. **FE:** the `.schema.ts`, `.server.ts`, `.functions.ts`, and
     `.queries.ts` files, one route, and one component. Note the list loading mode in the module's `ui.md`.

4. **Reuse and blast radius.** Read the `## Codebase findings` of the module README, or the plan's design note. For
   each symbol that the track changes, run `codegraph callers <symbol>` when `.codegraph/` exists
   (`docs/conventions/discovery.md` §1). List the shared primitives that the track must reuse, one line each.

5. **Rules.** List the rule IDs that this track touches, one line each. Then list the headings of the anti-pattern file
   of the track's dev-flow skill. Read an entry when its rule applies to your task.

## Output format

One message:

```markdown
## Feature Context: `<feature>` (<BE | FE hr-web | FE employee-web>)

### Module docs and plan
> Module docs: `docs/modules/<feature>/` — [purpose, business rules, SOP decisions, the track's files]
> Plan: `<path>` — tasks <N>–<M> of this track, each with REQUIRED SKILL and Verification
> Execution Context: mode <1|2|PENDING>, executor <...>

### Contract
[BE: table definitions, dto.go, permission keys] [FE: openapi.json paths, x-permission, DTO names]

### Neighbor reference: `<neighbor>` (shape: <shape>)
[BE] Service, repository, handlers, routes: signatures, transaction and Company use, permission checks
[FE] Server functions, queries, schema, route, component: signatures, middleware, key factory, list mode

### Reuse
[one line per shared primitive]

### Rules and anti-patterns
[one line per rule ID or heading]

Ready to invoke `<backend-dev-flow|frontend-dev-flow>`.
```

## Fallback behavior

| Situation | Action |
|---|---|
| Plan missing | Stop: "No plan for this feature. Run feature-discovery, feature-design, then feature-plan." A Fast or Bug plan mini does not use this skill |
| Module docs missing | Stop, unless the plan is a platform change with a `## Discovery` section |
| BE: no migration for the feature | Note "Tables not yet defined — the database task creates them" |
| FE: paths missing in `openapi.json` | Stop: "Contract not yet committed. The backend contract comes first" (flow §6.2) |
| FE: the plan names no app | Stop; the plan is incomplete |
