# CI Workflow

**State on 2026-12-30: planned. No workflow file exists, and the repository has no remote** (ADR 0013). The local gate of
`backend-verify` and `frontend-verify` is the only proof. The release branch model and the deployment target are open, so
no release or deploy job is planned here.

The first job with a remote creates the workflow and turns this page into its description.

## Planned jobs

| Job | Runs | When |
|---|---|---|
| `changes` | path filters | every push to `main` and every pull request that is not a draft |
| `backend` | the steps of `AGENTS.md` → Definition of done (backend), plus the contract check | a backend, shared, or unknown path changed |
| `frontend` | the steps of `AGENTS.md` → Definition of done (frontend) for both web apps | a web app, package, contract, or unknown path changed |
| `ci-ok` | fails when a needed job did not pass | always; the one required check |

## Rules for the first workflow

- It runs the same commands as the local gates. A difference between the two is a defect.
- An unknown path runs both jobs. A change of `packages/` or `openapi.json` checks both web apps.
- A change of only docs, skills, or agent config runs the script checks of `POLICY.md` item 2a.
- Tests use a real PostgreSQL 18 and Redis 8 from service containers. This is the one place with containers (ADR 0002). The
  role `hris_app` exists before the first migration.
- The job regenerates `openapi.json` and the `store` packages, and fails on a difference.
- The environment holds values for CI only. A real secret never goes into the file. A script checks that each required key
  of the config loader is present.
- `permissions` stays read-only. Pin each action to a full commit SHA, because a tag can move.
- Run `govulncheck` and `bun audit` also once a week, because an advisory appears without a commit.
- `gosec` runs inside `golangci-lint`. `go mod verify` runs before the build. The linter has the same version as on the machines.
- Go migrations: from an empty database up, down to zero, and up again. From the first release on, also from the schema of the
  last release, with the tests of that
  release against the new schema (D15).
- Keep `go version -m` of each program with the release: the list of modules inside it.
- k6 tier 2 never runs on a shared runner (T12).

## Before you change the workflow

1. Run each changed command locally first.
2. Open the change as its own pull request.
3. Read the run to the end. A job that was skipped proves nothing.
