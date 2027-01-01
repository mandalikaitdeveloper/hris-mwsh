# CI Workflow

**State on 2027-01-01: built** (ADR 0027). `.github/workflows/ci.yml` runs on each push to `dev` and on each pull request
into `dev` that is not a draft. `.github/workflows/audit.yml` runs each Monday. No release or deploy job exists, because the
deployment target is open.

## Jobs of `ci.yml`

| Job | Runs | When |
|---|---|---|
| `changes` | `scripts/ci-changes.ts`: which heavy jobs the change needs | always |
| `repo` | the steps of `AGENTS.md` → Definition of done (docs, skills, scripts). On a pull request also the branch name, the commit messages, and the plan gate | always |
| `api-static` | `go mod verify`, then `backend-verify.ts` without `test` and `web`. It fails when the committed contract is old | an API, shared, or unknown path changed |
| `api-test` | the migrations up, down to zero, and up; then `go test -race` | as `api-static` |
| `web` | the steps of `AGENTS.md` → Definition of done (frontend) for both web apps, `bun audit` included | a web app, package, contract, shared, or unknown path changed |
| `ci-ok` | fails when a needed job did not pass | always; the one required check |

`audit.yml` runs `govulncheck` and `bun audit`, because an advisory appears without a commit. Start it by hand on the Actions page.

## Rules

- CI runs the same commands as the local gates. A difference between the two is a defect.
- One difference is wanted: a change of API code alone skips the type check of the web apps. They read only
  `apps/api/openapi.json` from the API. A new contract runs the job `web`, and an old one fails `api-static`.
- A path that no rule of `scripts/ci-changes.ts` names runs every job. Add a rule with its test case.
- Tests use a real PostgreSQL 18 and Redis 8 from service containers. This is the one place with containers (ADR 0002). The
  role `hris_app` exists before the first migration.
- The repository is public, and a stranger can open a pull request. Never use `pull_request_target`, a secret, or a wider
  token in these files. Give a text of the pull request to a script through `env` only. `scripts/workflows.test.ts` checks the first three.
- Pin each action to a full commit SHA, because a tag can move.
- `golangci-lint` and `govulncheck` have the same versions as on the machines. Change both places in one commit.
- `gosec` runs inside `golangci-lint`.
- From the first release on, the migrations also start from the schema of the last release, with the tests of that release
  against the new schema (D15).
- Keep `go version -m` of each program with the release: the list of modules inside it.
- k6 tier 2 never runs on a shared runner (T12).

## Before you change the workflow

1. Run each changed command locally first.
2. Open the change as its own pull request.
3. Read the run to the end. A job that was skipped proves nothing.
