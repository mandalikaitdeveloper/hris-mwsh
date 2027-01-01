# 0026 Release branches

Status: Accepted 2027-01-01 (owner). ADR 0027 ends the local replacement of `ci-ok`. It replaces the local-only part of ADR 0013: a remote exists now.

## Context

The repository has a public remote. The owner wants `dev`, `staging`, and `main`, with `dev` as the default branch, and
only the files that run the apps on `staging` and `main`.

## Decision

- `dev` holds the full repository. Each job starts from `dev` and merges into `dev` with a pull request.
- `staging` and `main` hold a release tree with their own history. They share no commit with `dev`.
- `bun scripts/release.ts staging` commits the release tree of `origin/dev` on top of `staging`. The commit message names
  the `dev` commit. `bun scripts/release.ts main` moves `main` to the commit of `staging`.
- The release tree is an allow list in that script (`RELEASE_PATHS`). A new root path stays on `dev` until somebody adds it.
- The owner approves each run with `--push`. Nobody merges or pushes to `staging` or `main` in another way.
- A `hotfix` starts from `dev` too.
- Until `ci.yml` exists, the full local gate replaces `ci-ok`.

## Consequences

- A merge of `dev` into `staging` or `main` would bring the docs, the agent files, and the full history with it.
- `main` always holds a commit that was on `staging` first.
- A release of a `hotfix` also brings every other change on `dev`. This is safe only while no production exists.
- The release branches do not run `packages/ui/test/tokens.test.ts`, because it reads `docs/DESIGN.md`.
- `dev` is public, so the docs, the reviews, and the plans are public too. `POLICY.md` → Vulnerability reporting applies to them.

## Revisit when

- Before the first deploy: the start of a `hotfix`, and the deployment target.
- The CI workflow exists: remove the local replacement of `ci-ok`.
