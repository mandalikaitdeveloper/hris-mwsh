# Worker spec

One text block per launch. Write it to a file in the session scratch directory and deliver it
with `transports.md`. Write it with a file tool or a quoted heredoc, then fill each value. Copy task IDs, skills,
rules, files, and commands from the plan. Never
write them from memory.

## Template

```text
Target:   Tasks <T..> of <plan path>, track <contract|be|fe|be-<module>|fe-<app>|docs>   App: <hr-web|employee-web|none>
Worktree: <absolute path>   Branch: <branch>
Change:   <one line per task, copied from the plan>

Read first:
  - /tmp/<topic>/handoff-<track>.md when it exists: it is the state of the earlier session.
    Check each SHA in it with `git log`. Continue from its `Next` line.
  - AGENTS.md, docs/ai-development-flow.md, the plan, and docs/modules/<module>/.
  - Run feature-context-load for this track before the first code task.
  - In a new worktree, run `codegraph init` once, then use the CodeGraph CLI before grep
    (docs/conventions/discovery.md §1). Reuse the primitives in the plan's Codebase findings.

Constraints:
  - After an `ask`, end your turn and wait for the answer. Never take the defaults without it.
  - Execution mode <1|2>. Base commit <sha>. Contract SHA <sha or "n/a">. Fork SHA <sha>.
  - REQUIRED SKILL per task — read the full file before that task and list it under "Skills read" in the report; a skill not listed counts as not read:
      <T4>: .agents/skills/<skill-a>/SKILL.md, .agents/skills/<skill-b>/SKILL.md
  - Rules to meet per task: <T4>: <rule IDs>. Read each cited row in `rules.md`.
  - Testing: docs/conventions/testing-policy.md. Write the failing test first where it
    requires TDD. Presentation-only UI: visual evidence, for employee-web on a 390 px viewport. Ask the
    orchestrator before an E2E write outside a `_uat_` database (FQ06). Never run the UAT phase; the
    orchestrator runs it in O7.5.
  - Environment: DATABASE_URL database <name>, Redis index <n>, API port <p>, web port <p>.
    Use only these.
  - Load (L003): one heavy command at a time, never in the background or in shards. Go: `-p 1 -parallel 4` after the packages.
    Vitest: `--maxWorkers=2`. While you work, run only the test that you change; the whole module once at the end.
  - Permissions: one plain command per Bash call. `rm -r`, `bunx`, `bun install`, `git checkout`, `git merge`, `psql`, and `go … -o` stop
    an unattended worker with a prompt. Leave scratch folders in place; the orchestrator removes them.
  - Do not change the plan, the module docs, or the scope. A material gap → stop with
    Outcome: failed and describe the gap.
  - RED evidence against old sources: back the files up under /tmp/<topic>/ and restore them
    with `cp`, never `git checkout`; its permission prompt stops an unattended worker.
  - Scratch and probe files go to /tmp/<topic>/ only. Never create them under apps/, docs/,
    or .agents/, and never run a recursive delete on a product path (flow §8.1).
  - Commit after each task with a Conventional Commit message. Give it one scope, without commas.
  - After each commit, rewrite /tmp/<topic>/handoff-<track>.md (format below).
  - Context: when your harness compacts or summarizes this conversation, finish or revert the
    current step. Rewrite the handoff file. Stop with Outcome: checkpoint, reason "context
    compacted". Never continue from the summary alone.

Ownership:
  - May write: <paths from the plan's ownership row>
  - May write: docs/reviews/<date>-<topic>-<track>-security.md (security evidence only)
  - Must not write: anything else, including the other tracks' paths, openapi.json and
    migrations after the contract SHA (unless this is the be track), docs/plans/, and
    docs/prd/README.md (the orchestrator writes the status).
  - Do not call GitHub (gh.ts). The orchestrator ticks issues from your report.

Unit of this launch:
  - <mode 1: "tasks up to the security checkpoint" | continuation | fix | mode 2: "task <T..> only">
  - Stop when the unit ends. Do not start the next unit.

Security row (when it is in this unit):
  - Run backend-security-review (be) or frontend-security-review (fe). Write every finding
    with a proposed fix to the security evidence file. Commit it. End with
    Outcome: checkpoint. Do not fix findings in this launch.

Final report (last message), in this order:
  1. Changed files
  2. Commands run, each with its exit code. Send each test run to a log file
     (/tmp/<topic>/<task>.log). Read its test result lines from that file
  3. RED → GREEN evidence per TDD task (failing output, then passing output). In every task, give RED evidence for each new guard test. Run it once on a broken form of the code
  4. Visual evidence paths for UI tasks. Take visual evidence with the browser of the harness (FQ06) into `.uat/` or `/tmp/<topic>/`. Never add a temporary test under `apps/` for it
  5. Skills read, per task
  6. Rules marked N/A, with reasons
  7. Commit SHAs
  8. Ledger rows for these tasks, in the plan's ledger format (docs/ai-development-flow.md §7)
  9. Outcome: succeeded | failed | checkpoint — with the reason (failed) or the stopped row
     (checkpoint)
```

For the `orca` transport, Orca adds its own `worker_done` and `ask` commands to the preamble.

## Handoff

The handoff file carries the work from one agent session to the next. Every launch is a
fresh session (`transports.md` §3), so this file and the plan ledger are the only memory.
The worker rewrites the whole file after each commit and before each stop:

```text
Plan: <path> · Track: <track> · Worktree: <path> · Branch: <branch> · Updated: <ISO time>
Done:
  - <T#> <sha> <one line: what changed, and the Verification result>
Next: <T#> — <the first step to do>
Open: <questions, decisions taken in this unit, failing commands with their log path>
```

Keep it under 40 lines. It holds facts only: no secret, no password, no plan text. The
orchestrator reads it after each stop and passes its path in the next spec.

## Variants

| Variant | `Change:` | `Ownership:` | Ends with |
|---|---|---|---|
| Docs (doc author is not the orchestrator) | Write or fix module docs or the plan | `docs/modules/<module>/`, the plan file | `succeeded` |
| Continuation (after a security checkpoint, mode 1) | Accepted security findings by ID with their fix, then the final track checks. Never the code review gate: the CODE review loop is that gate (flow §7) | Track ownership | `succeeded` — this settles the track |
| Next task (mode 2) | The next task only; add "Previous report: <path>" | That task's files | `succeeded` or `checkpoint` |
| Fix (after a CODE review round) | Accepted findings by ID with the reviewer's fix text | Only the files in those findings | `succeeded`; report the new SHA after the track checks pass |

## Track checks

Each task runs its own `Verification`. At the end of a launch, the worker runs the checks of its track:

| Track | Checks |
|---|---|
| contract | The `be` checks, then `bun turbo run openapi --filter=@hris/api` and `bun turbo run build --filter=@hris/api-client` |
| be | In `apps/api`: `golangci-lint run ./...`, `golangci-lint fmt --diff`, `go tool sqlc diff`. From the root: `go -C apps/api test -race ./internal/modules/<module>/...` and `bun .agents/skills/backend-verify/scripts/check-backend-rules.ts` |
| fe | `bun run lint:web`, `bun turbo run check --filter=@hris/<app>`, the feature tests (`frontend-testing`), `bun .agents/skills/frontend-verify/scripts/verify-greps.ts`. After a change in `packages/`, check both apps |
| docs | links resolve; `git diff --check`; `bun run check:refs` |

The full gates (`backend-verify`, `frontend-verify`) run once, by the orchestrator, in O7.
Before the orchestrator accepts or pushes a backend task, it runs `bun .agents/skills/backend-verify/scripts/backend-verify.ts --skip test,web`: the static
gate of CI (L008).
