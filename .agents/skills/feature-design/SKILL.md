---
name: feature-design
description: 'Standard and Full design after the Ready stop: ask only the open design choices, set the app (hr-web or employee-web) and mode (Company or Group), write the module docs in docs/modules/. Use for "rancang fitur", "desain modul", or before feature-plan.'
---

# Feature Design

**Team mode position:** `SA` writes `README.md` and `ui.md`; `ARC` writes `api.md`, `data.md`, `flow.md`, and the
ADRs (`docs/team.md` → Position boundary).

Turn the Ready requirements into module docs. The output is the folder `docs/modules/<module>/`
(`module-documentation`), not a separate spec file. `feature-discovery` owns the **what** and
the **why** (problem, rules, examples, coverage). The design says **how the system meets
them**: screens, API, data, and flows, in that order when the change has screens (step 3). The
plan says **who does what, checked how**. This skill writes no tasks.

**Gate:** an active job-type branch (`start-feature`, `docs/ai-development-flow.md` §2.0) and
a `Ready:` line from `feature-discovery` step 7. Without it, run `feature-discovery` first. A
`bugfix/` or `refactor/` branch escalated to Standard or Full keeps its prefix; its plan mini is
an input of `feature-discovery`.

| Tier | Output of this skill |
|---|---|
| Full | The complete `docs/modules/<module>/` folder for the change |
| Standard | The delta: only the touched files and sections of `docs/modules/<module>/`, items marked `planned`. A platform change writes an ADR in `docs/architecture/` instead |
| Fast, Bug | Not used. The plan mini holds the design (`feature-plan`) |

## Steps

### 1. Load context (no questions yet)

Read, in this order, and stop reading when the scope is clear:

1. The `Problem and impact`, `Business rules`, `Acceptance criteria`, `Coverage`, and
   `Clarifications` sections from `feature-discovery`. They are fixed inputs: do not ask them
   again and do not change them silently.
2. `docs/product-context.md` — vocabulary and domain limits. If the work needs a `PENDING`
   section, put it in the question batch.
3. `docs/modules/README.md` and the docs of every module the change touches.
4. The rule catalog of each touched track, once per session: `backend-dev-flow/references/rules.md`,
   `frontend-dev-flow/references/rules.md`. `docs/DESIGN.md` for UI scope.
5. The open decisions in `AGENTS.md`. If the change depends on one, it goes in the batch.

`feature-discovery` wrote the `## Codebase findings` and the research. Add only the findings
that a design choice needs (`docs/conventions/discovery.md` §1). Do not ask what the findings
already answer. End the findings with a recommendation and its reason. Lead the question batch
with that recommendation.

Design only the modules that the owner named. When a session covers several, write one module folder per
module in one pass and ask one batch, grouped by module.

**State the app of every screen and operation, and the mode of every `hr-web` item** (ADR 0005, 0008):

| Question | Answers |
|---|---|
| App | **`apps/hr-web`**: HR management, `/hr/*`, a permission key per operation (S01). **`apps/employee-web`**: a PWA for the phone, `/me/*`, only the own rows; the session fixes the person and the Company (S05) |
| Mode (`hr-web` only) | **Company**: one Company, page under `/c/$companyId/`. **Group**: setup work for several Companies, page under `/group/`, operation under `/hr/group/`, its own key, and one transaction per Company |

- Attendance, leave, overtime, payroll, and other operational data are never Group work.
- A Group item needs a setup reason in the README. Without one, it is a Company item.
- A feature for both apps has one module, one service, and two sets of screens. Design each set for its own user.
- No business rule lives in a web app. `/me/*` stays neutral of its client, because a native app can call it later.
- For `employee-web`: design for 390 px first. Say what the screen shows without a connection. Offline writes, location,
  photo, device binding, and push are open decisions: ask, never assume.
- When the requirements do not settle an answer, ask it in step 2. Never choose the Group mode silently.

### 2. Ask the design choices

The business questions are closed at Ready. Ask only the **design choices** that the
requirements leave open, in the format of `feature-discovery/references/coverage.md` §3. At most
4 per dialog. With no open choice, skip this step and say so. Each question has a recommended default with its
source. The user can answer "default".
Record each answer in `Clarifications`.

A design choice that changes a rule or an example reopens it. Go back to `feature-discovery`
step 6 for that item, and ask the Ready stop again.

Ask only what changes the design. Pick from these topics, in order of impact:

| Topic | Example |
|---|---|
| App and mode (ADR 0005, 0008) | "Is this screen for HR (`hr-web`), the employee (`employee-web`), or both? In `hr-web`: one Company or Group? Default: `hr-web`, one Company." |
| Screen flow (CV7) | "Approve from the list row, or only from the detail? Default: detail, one confirm dialog." — one flowchart card per option |
| Actors, permissions, scope (S01, S05, S27) | "Can this role see employees of other divisions? Default: no." |
| Data and delete strategy (D11) | "Restore an archived division? Default: yes, soft delete." |
| States and transitions (D12) | "Can an archived employee become active again? Default: yes, with a reason." |
| Background work (J01–J03) | "Email after the change? Default: a job inserted in the same transaction." |
| List loading mode (FD04) | "Mode daftar untuk <screen>? 1 = paginasi (default), 2 = infinite scroll, 3 = infinite + virtualisasi" — one line per list screen |
| Contract compatibility (H06) | "Can the list response change shape? Default: additive only." |

If the answers open a new material choice, ask one more batch. Never more than two batches
without showing a draft.

When a question has a visual trade-off (screen flow, state machine, ERD, screen layout, list
mode), load
the `design-board` skill, write the option cards, and run its render script with `--board`.
Send the output path with the batch. The chat message still holds every question; the board
mirrors it.

### 3. Find the elements (a change with screens)

Skip this step when the change has no screen (a job, a platform change, an API-only module).

Write `ui.md` first (`module-documentation/templates/ui.md`), before any endpoint or table:

1. **Screen flow:** one Mermaid flowchart of places (screens, dialogs) and connection lines
   (the action that moves the user). Mark the entry point per role. Under 12 nodes; split by
   role when bigger.
2. **Floorplan per screen:** read `docs/DESIGN.md` and load `frontend-design`. Choose the floorplan and
   the place of each action with it. Write it in the `Floorplan` column of `ui.md` → Screens, next to
   the app and the mode. A choice with a real trade-off is a design question for the user.
3. **Elements per screen:** one wireframe from the floorplan and one `Elements` table. Each row
   names the data shown, the action, its endpoint (method and path), its permission, and its
   `ACn`.
4. **Permission matrix:** role × action, every cell `allow` or `deny`. `employee-web` has no
   matrix: write `own rows only`.
5. **Screen per AC:** add the `Screen` of each acceptance criterion in `README.md`.

Then derive, in this order:

- `api.md`: the union of the endpoint cells. The Consumer rule of `module-documentation`
  rule 2 applies. A read may serve one screen; a write stays on the resource that owns the
  invariant (D12–D14, S10, S11).
- `data.md`: the fields the screens show, plus the invariants and the delete strategy (D11).
  Normalize as `backend-database` says; a screen does not dictate a table.
- `flow.md`: the state machine behind the actions, the jobs, the cross-module calls.

The reason: a contract derived from the screens is stable before the contract lock (flow
§6.2). A contract derived from the ERD changes when the frontend starts.

### 4. Choose the approach

- One clear approach: state it and the reason in one or two lines.
- A real trade-off: show 2 approaches in a small table (cost, risk, reversibility) with one
  recommendation. Do not invent a third option to fill a table.

### 5. Write the module docs

Load `module-documentation`. Create or update only the module docs that the change needs.
With screens, follow the order of step 3. Mark new items `planned (<plan path>)`; write the plan path when
`feature-plan` creates it. Add the module to
`docs/modules/README.md` if it is new. The PRD row (`docs/prd/README.md`) belongs to the
session that talks to the user: the inline session or the orchestrator writes it, a docs
worker never does.

A change that touches two modules updates both folders. Cross-module calls go in `flow.md` of
the calling module.

A platform change has no module folder. Describe its delta to `docs/DESIGN.md`, an ADR, or a
skill in the plan's design section; the plan's docs task writes it after the approval (plan gate).

### 6. Check before you show it

- [ ] Every user answer appears in the docs, and every `Clarifications` entry still holds.
- [ ] No business rule or term is invented. Each assumption is an `ASSUMPTION` row in
      `Clarifications`.
- [ ] Each acceptance criterion can be tested or checked visually.
- [ ] Each screen and operation states its app, and each `hr-web` item its mode. Each Group item has a setup reason.
- [ ] Each kind of personal data has a purpose, a permission, and a retention period, and a row in the
      README `Personal data` table (`docs/conventions/privacy.md`).
- [ ] Permission keys, references to other modules (S27), delete strategy, and contract compatibility
      are decided. A changed response lists each old field as kept or dropped (H06).
- [ ] `data.md` names the database constraint of each invariant (D13). A unique index on Company data
      starts with `company_id` (ADR 0009).
- [ ] Each check before a side effect names its lock (D14). Each submit that changes status, money, or a
      balance names its idempotency scope (S11).
- [ ] With screens: the Consumer rule (`module-documentation` rule 2) holds. Every
      `Elements` data name has a source in `data.md` or `api.md`. No permission matrix cell
      is empty.
- [ ] `SOP decisions` lists every choice with its rule ID. Read the row of each cited rule; the design
      covers each of its clauses.
- [ ] The `module-documentation` checklist passes.
- [ ] Each "existing behavior" that the design relies on cites its `path:line`; a behavior that
      no file implements is work for the plan.

### 7. Commit and review

Commit the docs (`docs(<module>): design <topic>`). Then:

- **Full:** run the DESIGN review now. In a pipeline, the orchestrator runs the loop. Inline,
  run `.agents/prompt-review.md` stage DESIGN when the roster names a doc reviewer.
- **Standard:** no review here. `feature-plan` sends the design delta and the plan as one
  DESIGN+PLAN review.

Do not ask the user to approve the design alone. The user approves the design and the plan
together, in the start bundle (`docs/ai-development-flow.md` §5, `feature-plan` step 7). An
answer from the question batch that changes the design is folded in before the review.
After the commit and the Full DESIGN review, the inline session or the orchestrator sets the
module's row in `docs/prd/README.md` to `designed`. `feature-discovery` added the row; add it
now only if it is missing. Then continue with `feature-plan`.

## Anti-patterns

| Do not | Do instead |
|---|---|
| One question per message | One dialog, at most 4, with defaults |
| Ask a business rule again, or change one silently | Use the Ready sections; reopen `feature-discovery` for a change |
| Ask what the code answers | Put it in `## Codebase findings` |
| Approve section by section, or the design apart from the plan | One start bundle: design and plan together |
| Write tasks, file lists, or code | Those belong to `feature-plan` |
| Put operational data in the Group mode, or compare employees of two Companies | Company mode; one Company per check (`docs/product-context.md` → Invariants) |
| Copy DTO fields or column types | Name them; the code is the source |
| Fill every template "for completeness" | Only the files the change needs |
| Describe a state machine or layout choice in prose | One card per option on the `design-board` |
| Write `data.md` or `api.md` before `ui.md` on a change with screens | Step 3: elements first, then the endpoints, then the tables |
| One `GET /<screen>-page` per screen for writes too | Reads may be per screen; writes stay on the owning resource (D12–D14) |
