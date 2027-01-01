# Execution Prompt

Use this template with any agent CLI (Claude Code, Codex CLI, OpenCode, AGY CLI). Start it after the user approves
the plan: the start bundle, or the Plan stop of a plan mini (`docs/ai-development-flow.md` §5). Replace the
bracketed values. Execution must not start with missing context or a missing mode.

```text
I want to execute this implementation plan.

Module docs:
- [docs/modules/<module>/ (the delta on Standard), or "-" for a Fast or Bug plan mini]

Plan:
- [repository-relative path]

Executors (agent and model per track, as recorded in the plan; I choose each, no default):
- [Claude Code / Codex CLI / OpenCode / AGY CLI / other]

Follow the repository execution workflow. Required:

1. Read `AGENTS.md` and `docs/product-context.md`. Load `backend-dev-flow` for backend tasks and
   `frontend-dev-flow` for frontend tasks. For UI tasks, read `docs/DESIGN.md` and load `frontend-design`.
   Follow `docs/conventions/testing-policy.md`.
2. Read the module docs and the full plan before you touch an implementation file. Run `feature-context-load` once
   per track (Standard, Full).
3. Load `feature-execute` and run its §1 gate before the first task. `Transport`:
   - `cli` or `orca`: a multi-agent run. Stop and tell me to use `.agents/prompt-pipeline.md`.
   - `inline`: this session builds; continue.
   - empty or `PENDING`: STOP and ask the run-shape question (`start-feature` step 4). Never choose it yourself.
   A plan mini has no `Transport` line: it runs inline in the session of its `Main executor`. When you are not that agent, stop
   and hand over (flow §5 → Executor rule).
4. If `Execution mode` is empty or `PENDING`, STOP and ask it as the start bundle:

   Execution mode?
   1 = Full execution — run to the end. Stop only for a real blocker.
   2 = Step-by-step — stop before every task.

   Do not infer the mode from the CLI, the model, the executor, an earlier session, or silence. Record my choice in
   the plan's `Execution Context`. Ask each roster field that is `PENDING` in the same dialog. Ask each track
   executor as a choice. A `PENDING` executor blocks every task (flow §5). If this session is not the executor of
   its track, STOP and ask.
5. Every task row must have `REQUIRED SKILL` and `Verification`. If one is missing, STOP and fix the plan. Do not
   infer the skill from file names or from this conversation.
6. Load the skill that the plan requires before you start its task.
7. Do not change the scope, the module docs, or the plan to cover a gap. If a gap is material, stop and ask.
8. Work on the plan's job-type branch (`docs/ai-development-flow.md` §2.0). Never on `dev`, `staging`, or `main`.
9. Scratch and probe files go to `/tmp/<topic>/`, never under `apps/`, `packages/`, `docs/`, or `.agents/`. Never
   run a recursive delete on a product path (flow §8.1).
10. Follow the test-first rules: `backend-testing` for services and operations; `frontend-testing` for server
    functions, queries, schemas, and helpers. Presentation-only UI needs visual evidence. Browser runs need no
    question, except an E2E write to a database without `_uat_` (FQ06, `docs/testing/browser-ui.md`).
11. After each task, run its `Verification` and show the output.
12. The gates run in both modes without waiting for me. The security gates (`backend-security-review`,
    `frontend-security-review`) run in this session; fix the accepted findings. The CODE review runs with the plan's
    `Code reviewer` (`.agents/prompt-review.md`); never review your own code. Loop with delta rounds until
    `APPROVED`. Stop for me only for a flow §5 blocker.
13. Full execution: continue without routine approval after each task passes its verification.
14. Step-by-step: before each task, write `Invoking <skill> for <T#> <layer>.` and wait. After the task, report the
    scope done, the commands and results, findings, open issues, and manual checks.
15. Then run the UAT phase when a screen changed, and `branch-finish`. It runs the full gate once on the final code.
    Report each step as it came out. The end stop (report and merge) is mine.

Start with:
- current branch and `git status`
- the module docs path and plan path you read
- the recorded execution mode and executor
- prerequisites already met (for example: `openapi.json` committed, PostgreSQL and Redis running, `api-client` built)
- the first task you will do
```

## Agent response contract

- Missing plan, or missing module docs on Standard and Full: stop. Ask for the path, or suggest
  `.agents/prompt-brainstorming.md`.
- Missing mode: stop. Ask for the mode.
- Failed baseline or failed test: diagnose with `bug-fix`. Never skip a gate, `t.Skip` or `.skip` a test, or relax a
  lint.
- Toolchain or service missing (Go, PostgreSQL, Redis, Chromium): report which step cannot run and why. Do not call
  the work done.
- Never claim the work is done without fresh command output from this session.
