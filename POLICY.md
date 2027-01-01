# Repository Policy

This policy covers use, contribution, security, and data handling for every workspace, package,
document, automation, and artifact in this repository. Agent workflow details live in
`AGENTS.md` and `docs/ai-development-flow.md`.

## Use

- Use this repository only to develop, test, deploy, and maintain the authorized HRIS system.
- Give access to the repository, environments, databases, Redis, and third-party services on a
  least-privilege basis.
- Do not copy production data, credentials, or secret configuration into issues, pull requests,
  logs, fixtures, screenshots, or documentation.

## Contribution

- Work on a job-type branch (`feature/`, `bugfix/`, `hotfix/`, `refactor/`, `chore/`, `docs/`;
  `docs/ai-development-flow.md` §2.0). Do not push to `dev`, `staging`, or `main` directly.
- Use Bun for JavaScript dependencies and scripts. Use the Go toolchain for the API.
- Write commit messages in Conventional Commits (`docs/ai-development-flow.md` §7).
  `branch-finish` checks them with `scripts/check-commit-msg.ts` before the push.
- Keep the layer boundaries in the backend and frontend rule catalogs.
- Add or update tests and docs when behavior, the API contract, configuration, or the workflow
  changes.
- Merge into `dev` only by the merge rule below: the local path while the repository has no
  remote, the pull request path when it has one.

## Enforcement layers

The agent deny rules (`.claude/settings.json`, `.gemini/settings.json`) are best-effort guards
on the client. Git accepts bundled short flags and abbreviated long options, so a glob cannot
block every bypass. The repo uses no Git hooks or agent hooks (`docs/ai-development-flow.md`
§8.2). The branch-name and commit-message checks are explicit `branch-finish` steps.

The binding control on `dev` is the merge rule below. It has two paths. `git remote` decides:
no remote means the local path; a remote means the pull request path.

`<base>` in every command is `origin/dev` when that ref exists, else the local `dev`.

## Merge rule, local path (no remote)

Check every item before a merge into the local `dev`:

1. The branch has a job-type prefix and a clean `git status --short`.
2. The full gate passed on the head commit in this session: `backend-verify` for a backend change,
   `frontend-verify` for a frontend change (both for a contract change), and the repo script tests
   (`AGENTS.md` → Definition of done (docs, skills, scripts)). A docs-only
   change needs only the script tests.
3. The merged change is the reviewed change (item 3 of the pull request path), or the job has no
   reviewer and the report says why.
4. No high or medium review finding is open. The report lists low findings as accepted risks.
5. The owner approves this merge in the conversation. An earlier approval does not carry over.
6. Merge with `git switch dev && git merge --no-ff <branch>`. Never squash or rebase: the reviewed
   SHAs stay in `dev`.

Never add a remote or push without a request from the owner.

## Merge rule, pull request path (a remote exists)

GitHub blocks a red merge only when branch protection is on. Without it, this rule is the control.
When the plan of the repository allows it, turn on protection for `dev`: require `ci-ok`, require an
up-to-date branch, and block force pushes and deletion.

Check every item before **Merge** on a pull request into `dev`:

1. The PR is not a draft, and its base is `dev`.
2. The `ci-ok` check on the latest PR head commit is green. Do not merge on a red, pending, or
   missing `ci-ok`. If `ci-ok` is missing, find the cause first and fix the workflow in its own PR.
   2a. **Docs-only PR.** When every changed file matches the `paths-ignore` list of `ci.yml`
       (`docs/**`, `.agents/**`, `.claude/**`, `.gemini/**`, `**/*.md`), GitHub starts no run, so
       `ci-ok` is missing. A file check and the local script tests replace item 2:
       - After a fresh `git fetch`, this command prints nothing:
         `git diff --name-only origin/dev...<PR head> | grep -vE '^(docs|\.agents|\.claude|\.gemini)/|\.md$'`.
       - The commands of `AGENTS.md` → Definition of done (docs, skills, scripts) pass on
         the head, with output seen in the session.
       - The PR body names this item and quotes the output. A new head needs a new check.
   2b. **No workflow yet.** While `.github/workflows/ci.yml` does not exist, `ci-ok` is missing on every PR. The full
       gate of `AGENTS.md` → Definition of done for each changed part, on the PR head in this session, replaces
       item 2. The PR body names this item and quotes the output.
3. The reviewed change is the change you merge. One of these is true:
   - The PR head is the commit the reviewer approved.
   - Every later commit only adds review records under `docs/reviews/`, UAT evidence under `docs/uat/`, or a QA
     report under `docs/qa/`, only adds rows to the
     plan's ledger table (or text under a plan mini's `## Record`), or is a merge from `dev`.
     Check both:
     1. `git diff <base>...<head> -- . ':!docs/reviews' ':!docs/uat' ':!docs/qa' ':!<plan>'` equals
        `git diff <approved-base>...<approved> -- . ':!docs/reviews' ':!docs/uat' ':!docs/qa' ':!<plan>'`. Compare them with
        `git patch-id --verbatim`: the two IDs must be equal. Never use `--stable` or the default
        mode: they ignore whitespace.
     2. The plan text above `## Ledger` (or `## Record` in a plan mini) is unchanged, and every
        changed ledger line is an added table row.
     A merge that resolves a conflict or changes code, docs, or a plan text fails this test: send
     the new head to the reviewer (`.agents/prompt-review.md` rule 4).
   - The job has no reviewer: `chore` or `docs` with reviewer `none` (`docs/ai-development-flow.md`
     §2.0), or a Bug fix with `Review: none (user decision)` in its bug report. The PR body says
     which.
4. No high or medium review finding is open. The PR lists low findings as accepted risks.
5. The owner approves the merge. Use a merge commit (not squash or rebase).

Never push to `dev` directly and never force-push it. If `dev` breaks, fix it with a new
branch (`hotfix/` or `bugfix/`); never rewrite its history.

## Release rule

`staging` and `main` hold only the files that run the apps (ADR 0026).

1. Run `bun scripts/release.ts staging` and show the owner the result. Add `--push` only after the owner approves.
2. Test the release on `staging`. Then do the same with `bun scripts/release.ts main`.
3. Never merge `dev` into `staging` or `main`, never commit on them, and never force-push them.

## Quality gate

Run the definition of done in `AGENTS.md` before a merge. If a gate fails, fix it or record it
as a blocker. Never pass a gate by skipping a check, deleting an assertion, or replacing a real
integration with a mock without an approved technical reason.

## Security

- Do not commit passwords, tokens, private keys, connection strings, cookies, or other secrets.
- Keep local configuration in ignored `.env` files. List every variable name, without a value,
  in the matching `.env.example`.
- Do not expose backend secrets to browser code. In each web app, only code in `src/server/` reads
  private environment variables. Never give a secret the `VITE_` prefix.
- Every new endpoint and page applies authentication and a permission check
  (`backend-auth`, `frontend-auth`).
- Validate all external input. Do not build SQL from strings or render untrusted HTML.
- Every Company-owned record and query enforces Company isolation (`docs/product-context.md`).
- A new dependency needs a clear purpose, a compatible license, and an acceptable security
  history (`govulncheck`, `bun audit`).

## Vulnerability reporting

Do not put details of an unfixed vulnerability in a public issue, discussion, or pull request.
Report it privately to the HRIS maintainers, with:

- The affected component and version or commit.
- Minimal reproduction steps.
- The impact and the abuse scenario.
- A proof of concept without sensitive data.
- A temporary mitigation, if one exists.

The maintainers triage, prioritize, prepare a fix, and coordinate disclosure after a mitigation
exists. Do not access, change, or extract data beyond what the approved verification needs.

## Data and privacy

- Use synthetic or anonymized data for development and tests. Employee identity,
  salary, bank, health, photo, attendance, and location data are personal data.
- Do not log personal data, credentials, tokens, or sensitive payloads.
- Apply retention and deletion per the module's delete strategy (D11) and the organization policy.
- Store exports, imports, backups, and test artifacts that contain data only in approved,
  access-controlled locations.

## Dependencies and supply chain

- Commit lockfile changes (`go.sum`, `bun.lock`) with the dependency change.
- Do not run unreviewed third-party scripts or binaries in an environment that holds credentials.
- Review security advisories. Upgrade in a controlled change with the full gate.
- Build release artifacts only from verified source and lockfiles (`-mod=readonly`, `--frozen-lockfile`).

## Enforcement

A change that breaks this policy can be rejected, sent back for revision, or rolled back from a
deployment. Escalate a security incident or a data exposure to the maintainers at once.
