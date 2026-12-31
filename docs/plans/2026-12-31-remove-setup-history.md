# Plan: remove the history of the flow setup

Date: 2026-12-31 · Branch: `docs/remove-setup-history` (flow §2.0) · Tier: Fast · Job: docs
Modules: - · App: -

## Brief

- Goal: the setup is done, so its first spec and plan only distract an agent.
- Expected result: the folder of the setup history and every link to it are gone.
- Non-goals: the ban of the plugin. The owner keeps it with its setting and its check, so the plugin never starts by itself.

## Design

Delete the two documents. Remove the links in `AGENTS.md`, `docs/ai-development-flow.md`, and `docs/plans/README.md`, and the exception for the folder in
`scripts/check-agent-refs.ts` with its test. Git keeps the old text.

Coverage: N/A (no product behavior).

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Verification | Depends |
|---|---|---|---|---|---|---|
| T1 | main | docs | the files above | – | every `check:*`, `bun test scripts ./.agents/skills` | – |

## Execution Context

- Plan approved: user, 2026-12-31 (a direct order in the conversation, then the order to keep the ban; no separate Plan stop)
- Execution mode: 1
- Session environment: `Env: local-dev · Harness: orca · Session: claude:opus-5.6`
- Main executor: claude:opus-5.6 (this session)
- Code reviewer: codex:gpt-6-luna medium
- Review cap: 1
- Finish: local merge after the user's `ya`

## Record

Security: n/a — no production source under apps/ changed

UAT: n/a — no screen changed

Lessons: none — the checks caught the missing plan
