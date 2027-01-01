# Plan: Release branches

Date: 2027-01-01 · Branch: `chore/release-branches` (flow §2.0) · Tier: Fast · Job: chore
Modules: - · App: `-`

## Brief

- Goal: the remote has `dev`, `staging`, and `main`, but the rules and scripts still use `main` as the working base.
- Expected result: work starts from `dev` and merges into `dev`. One command releases `dev` to `staging`, and one
  command releases `staging` to `main`. Internal files never reach `staging` or `main`.
- Non-goals: the CI workflow (its own job, `chore/ci-workflow`), the deployment target, branch protection on GitHub
  (it needs the admin account), and a rewrite of approved records.

## Design

1. `dev` holds the full repo and is the default branch. `staging` and `main` hold a release tree with its own history.
2. `bun scripts/release.ts staging` fetches, builds the release tree from `origin/dev`, and commits it on top of
   `origin/staging`. The commit message names the `dev` SHA. It uses a temporary index, so the checkout does not change.
3. `bun scripts/release.ts main` moves `main` to the commit of `origin/staging`, as a fast-forward only.
4. Both commands only print the result. `--push` sends it, never with force. The owner approves each `--push`.
5. The release tree is an allow list: `apps/`, `packages/`, and the named root config files. A new root path stays out
   until somebody adds it. `packages/ui/test/tokens.test.ts` stays out, because it reads `docs/DESIGN.md`.
6. `baseRef` returns `origin/dev`, else the local `dev`. The branch check refuses `dev`, `staging`, and `main`.
7. A `hotfix` starts from `dev`, because `main` has no shared history. It then releases all of `dev`. The owner looks at
   this again before the first deploy.
8. Until `ci.yml` exists, the full local gate on the PR head, quoted in the PR body, replaces `ci-ok`.

Coverage: N/A for the product categories (no product behavior, data, or screen changes). The branch contents are Clear
(owner, 2027-01-01). Points 7 and 8 are Clear (owner, Plan stop).

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Verification | Depends |
|---|---|---|---|---|---|---|
| T1 | main | release script | `scripts/`: the new release script and its test | `start-feature` | `bun test scripts` (fails first): allow list, parent, no internal path, fast-forward only, no push without the flag | – |
| T2 | main | base branch | `scripts/base-branch.ts`, `scripts/check-protected-branch.ts`, `scripts/check-plan-gate.ts`, `scripts/check-commit-msg.ts`, `.agents/skills/github-tracking/scripts/gh.ts`, and their tests | `github-tracking` | `bun test scripts ./.agents/skills` (fails first) | – |
| T3 | main | rules | `AGENTS.md`, `POLICY.md`, `docs/ai-development-flow.md`, `docs/team.md`, `docs/testing/ci.md`, `docs/conventions/operations.md`, a new ADR 0026 that replaces the trunk rule, `.agents/prompt-*.md`, and the skills that name `main` as the base | `module-documentation` | `bun run check:refs`, `check:workflow`, `check:skills`, `check:lessons`; a grep finds no rule with `main` as the working base | T1, T2 |

## Execution Context

- Plan approved: user, 2027-01-01 (Plan stop, flow §5)
- Execution mode: 1 (after the Plan stop; flow §5)
- Session environment: `Env: local-dev · Harness: orca 1.4.329 · Session: claude:claude-opus-5-6`
- Main executor: claude:claude-opus-5-6 (this session)
- Code reviewer: codex:gpt-6-luna medium (read-only CLI)
- Review cap: 2
- Finish: push + draft PR into `dev`; the user approves the merge

## Record

Review: [round 1](../reviews/2027-01-01-release-branches-code-r1.md) `REVISE` (one medium finding, fixed),
[round 2](../reviews/2027-01-01-release-branches-code-r2.md) `APPROVED` at `787ec78`.

Verify: `bun test scripts ./.agents/skills` 262 pass, 0 fail. `check:refs`, `check:workflow`, `check:skills`, and
`check:lessons` pass. A dry run of the release gives the same tree as the first manual snapshot (`105d8fd`).

Security: n/a — no production source under apps/ changed

UAT: n/a — no user-visible change

Lessons: none — no mistake of this job is likely to repeat.
