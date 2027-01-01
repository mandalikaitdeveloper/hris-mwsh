# 0013 Merging without a remote

Status: Accepted 2026-12-30. ADR 0026 replaces it for the remote and the base branch.

## Context

The repository has no remote yet. The rules for pull requests and CI cannot run.

## Decision

- Without a remote: run the full gate on the branch, show the user the result, and merge into the local
  `main` only after the user approves.
- With a remote: the pull request path with `ci-ok` applies from the first push.
- `POLICY.md` owns both paths. `branch-finish` and `github-tracking` follow it.
- Only the owner decides to add a remote.

## Consequences

- No CI run proves the work until a remote exists. The local gate is the only proof.

## Revisit when

- The first remote exists.
