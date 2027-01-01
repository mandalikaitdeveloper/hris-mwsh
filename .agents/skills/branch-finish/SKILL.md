---
name: branch-finish
description: 'Close a branch after every task and gate, or after bug-fix: fresh verify, docs and ledger check, readiness level, then the local merge or push and PR; the user approves the merge. Use for "tutup branch", "bikin PR", "siap merge".'
---

# Branch Finish

**Team mode position:** `QA` for the final gate and the QA report; the track position for a track PR (`docs/team.md`
→ Position boundary).

"Done" needs evidence from this session on the final code. `<base>` is `origin/dev` when that ref
exists, else the local `dev`.

## 1. Gate

- [ ] Every plan task has a ledger row with a commit (or the bug report exists).
- [ ] The security and code review gates of every touched track are closed, with dispositions.
- Fast tier (plan mini): skip the two items above. When production source under `apps/` or `packages/` changed,
  the plan mini's `Security:` line holds the result of the Fast security check (flow §2.1). A `docs` job with a
  reviewer (flow §2.0) still needs its review
  record in `docs/reviews/` at the final commit.
- Bug tier (`bugfix`, `hotfix`, plan mini): the bug report in the plan mini's `## Record`
  replaces the ledger. Its `Security:` section closes the security gate. The code review gate closes with the
  `bug-fix` §7 review
  file at the final commit, `Review: none (user decision)`, or the user's hotfix decision.
- [ ] The QA report exists with `Result: PASS` when `docs/qa/README.md` requires one.
- [ ] `git status --short` is clean, or shows only files you will commit now.
- [ ] `bun scripts/check-protected-branch.ts --branch "$(git branch --show-current)"` exits 0
      (job-type prefix from `docs/ai-development-flow.md` §2.0, never `dev`, `staging`, or `main`).
- [ ] `bun scripts/check-commit-msg.ts --range <base>..HEAD` exits 0 (Conventional
      Commits). The repo has no Git hooks (flow §8.2), so this step is the check.
- [ ] Before a merge of `<base>` into the branch, compare both sides for a repeated migration version or module
      rule id (BR, AC, AB, Q). Renumber the later branch first, then merge.
- [ ] `bun run check:plan-gate` exits 0: no commit changed another path before the plan approval.
- [ ] `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`, and `bun run check:lessons` exit 0.
- [ ] A job that changes docs, skills, or scripts: `bun test scripts ./.agents/skills` passes.

A failed item stops here. Go back to `feature-execute` or `bug-fix`.

## 2. Verify fresh

**UAT first.** When the job changes a screen, form, route, or user flow and no UAT ran, run the UAT phase now
(`docs/testing/browser-ui.md` → UAT phase). It needs no question (FQ06), and a fix after it would make the gate stale.

Then run the full gate for each touched track once on the final commit. Never run the same gate twice on one commit.

- **Reuse** the output of an earlier run, for example O7 of the `orchestrator`. This holds only when nothing but review
  records, a QA report, or ledger rows followed it (flow §1). Name the commit it covers.
- Rerun when the final code changed since, or when the evidence became invalid
  (`docs/conventions/testing-policy.md`).

| Changed | Gate |
|---|---|
| `apps/api` | `backend-verify` |
| `apps/hr-web`, `apps/employee-web`, `packages/` | `frontend-verify`, for each app that the change reaches. A change in `packages/ui`, `packages/web-core`, or `packages/api-client` reaches both |
| `openapi.json`, root config | both. Run `bun install --frozen-lockfile` first |
| docs, skills, scripts only | the §1 checks |

A step that cannot run (tool missing, PostgreSQL down) limits the readiness to `Implementation complete`; name the
step.

When tracking is on, tick the gate boxes of each track issue now: `issue tick --number <n>
--task G1` (security) and `--task G2` (code review). Report a failed tick; do not retry it.

## 3. Docs and records

The status edits come before the last CODE review round (`feature-execute` §4 step 3,
`orchestrator` O7), so the approved commit contains them. Check:

- `docs/modules/<module>/`: items of this change are `implemented`; the plan link is there.
- `docs/prd/README.md`: the module rows are `implemented` (only rows that exist).
- The plan: every ledger row filled; the review records in `docs/reviews/` are linked.
- Every PRD row and module status line that names the slice: `grep -rn "<slice>" docs/prd docs/modules`.
- Module docs: set each merged earlier slice to merged, and close each follow-up this branch fixed.
- UAT (`docs/testing/browser-ui.md` → UAT phase): the plan's `## Record` has one `UAT:` line.
  It names the report `docs/uat/<date>-<topic>.md`, or says `n/a — <reason>`, or
  `skipped — user said no` (the user stopped the run). A run needs the user's sign-off line.

After the approval, add only ledger rows and `docs/reviews/` files, committed as
`docs(<module>): finish <topic>`. `POLICY.md` item 3 does not name a UAT or QA report: a commit that adds one
after the approval needs a delta round. A status edit missing now is a change after the approval:
make it, then send the new head to the reviewer (`POLICY.md` → Merge rule, item 3).

Lessons (once per job, also for a docs job without a code track):
- Read the ledger rows with a failed command, a retry, an accepted review finding, or a user
  correction. For a mistake that can repeat, record a lesson (`lessons-learned`). Put its rule with the
  lesson id in the skill or catalog that owns the topic. Prefer a lint, a test, or a script check.
- A one-step slip or a product decision needs no lesson.
- When `check:lessons` prints `fold: due`, report it. Do not fold in this branch.
- The finish report ends with `Lessons: L0NN | none — <reason>`. A Bug job wrote this line in
  `bug-fix` §8: reuse it.

## 4. Readiness

State exactly one level with its evidence. Never claim a higher level than the evidence shows.
A build does not prove UI behavior.

| Level | Needs |
|---|---|
| Implementation complete | Tasks done; some verification missing — name it |
| Ready for PR | Fresh full verify green; gates closed; UAT passed or `n/a`; docs current |
| Ready to merge | Local path: every item of `POLICY.md` → Merge rule, local path, except the user's `ya`. With a remote: Ready for PR + `ci-ok` green + no open blocking review |
| Ready to deploy | Ready to merge + migration, rollback, configuration, and observability checks |

## 5. Hand over

Ask the UAT sign-off on the result in the same dialog as the readiness report.

Run `git remote`. The output decides the path.

### Local path (no remote)

1. Report the readiness level and every item of `POLICY.md` → Merge rule, local path, with its
   evidence. List the open findings.
2. Ask: `Merge ke dev lokal? ya / belum`. Only `ya` for this branch counts.
3. On `ya`: `git switch dev && git merge --no-ff <branch>`. Report the merge SHA. Then §7.

Do not add a remote, push, or run the `github-tracking` scripts on this path.

### Pull request path (a remote exists)

Push and open the PR only when the user says so in this session, or the plan's `Finish` says
`push + draft PR`. Otherwise ask before the push. Push once per batch: commit the review records, the
ledger rows, and the rule edits first.

```bash
git push -u origin <branch>
bun .agents/skills/github-tracking/scripts/gh.ts pr create --draft --head <branch> \
  --title "<type>(<module>): <summary>" --body-file <file>      # prints the PR url
# team mode, track PR: add --base <feature branch>
bun .agents/skills/github-tracking/scripts/gh.ts pr checks --sha <head sha>   # once; no loop
```

The script uses the REST API with the git credential token (no `gh` install). Report `no check
runs` or `in_progress` as "CI pending", never as green. `Ready to merge` needs a completed
`ci-ok: success`, or the `POLICY.md` item 2b evidence while no `ci.yml` exists. A docs-only PR starts no run: use the `POLICY.md` item 2a checks.

PR body (with `GitHub tracking: yes`, end it with `Closes #<issue>` per track issue the PR
completes and `Milestone: #<n>`; `github-tracking` → PR opened):

```markdown
## Summary
<what changed and why, 3–5 lines>

## Scope
- Tier: <Fast | Standard | Full | Bug> · Apps: <hr-web | employee-web | both | none>
- Team mode: <solo | team>; positions: SA=<name>; ARC=<name>; BE=<name>; FE=<name>; QA=<name>
- QA report: docs/qa/<file>.md (<PASS>), or n/a — <reason>
- Module docs: docs/modules/<module>/
- Plan: docs/plans/<file>.md
- Reviews: docs/reviews/<files>

## Verification
<backend-verify and/or frontend-verify report, as it came out>

## Risks and follow-ups
- <accepted low findings, unverified steps, open questions>
```

End the body with the attribution line that the session's commit and PR instructions require.

## 6. Merge a pull request

The user merges. Before you call a PR ready to merge, report each item of `POLICY.md` → Merge rule,
pull request path, with its evidence. Give the approved review file and SHA, plus the diff
comparison when the head moved after the approval. List the open findings.

Branch cleanup: with `GitHub tracking: yes`, ask once, with the §4 readiness report and before
the push (`github-tracking` → Branch cleanup). A `keep` answer adds a ledger `cleanup` row.

```text
Branch cleanup setelah merge? 1 = hapus otomatis (default repo), 2 = simpan branch
```

After the user reports the merge:
1. Run `pr view --number <n>` for the merge SHA. On `2`, restore the branch at the head SHA.
2. If the repo auto-delete is off, ask `hapus branch?`. Run `git push origin --delete <branch>` only
   on `ya`.
3. When tracking is on, close the open track issues, then the milestone when every issue is
   closed (`github-tracking` → PR merged).

Team mode (`docs/team.md`): a track PR targets `<branch>`, not `dev`, and the peer position
reviews it. Only the final PR from `<branch>` to `dev` runs this section in full.

## 7. Cleanup

Run this after the user reports the merge, or when the user closes the branch. Verify each
target before the delete (flow §8.1). Ask once for the worktrees; the other steps need no
cleanup go-ahead. A harness approval prompt for `rm` or `git worktree remove` is separate:
answer it as the harness asks.

1. Worktrees of this branch and its tracks: run `git worktree list`. Ask for the go-ahead.
   Then remove them, one per command, with the harness that made them (flow §2.0a): `orca worktree rm --worktree id:<id> --json`
   under `orca`, `git worktree remove <path>` under `cli`. Never remove the main
   checkout.
2. Scratch: delete `/tmp/<topic>/` and `.design-board/<topic>.html` (both outside the package).
3. Databases: `dropdb` each `hris_core_<topic>*` database of this branch, the UAT database included (it asks). Never
   drop
   a name without the prefix `hris_core_`, and never `hris_core_dev` (ADR 0002).
4. UAT: delete `.uat/<topic>/` (gitignored). For a closed, unmerged PR, also run
   `bun .agents/skills/github-tracking/scripts/gh.ts release delete-asset --topic <topic>`.
5. Harness caches outside the product paths: `.turbo/` and `node_modules/.cache/` at the root. Check each with
   `git check-ignore -q <path>` before the delete. Delete one path per command, never with a wildcard.
6. Build output under `apps/` is a product path: do not delete it (flow §8.1). Report its size with `du -sh`; the user
   deletes it. The Go build cache is shared with other projects: leave it.
7. Report the sizes freed and the paths removed in one line.

## Never

- Push to `dev`, `staging`, or `main`, force-push a shared branch, or merge into `dev` without the user's `ya`. The one way to
  `staging` and `main` is `scripts/release.ts` (ADR 0026), with the user's `ya` for each `--push`.
- Call a branch or a PR ready to merge while one item of the `POLICY.md` merge rule fails.
- Mark the PR ready for review below `Ready for PR`.
- Delete a product path, files of another worktree, or a cache that is not gitignored (§7).
- Delete a branch or worktree without the user's go-ahead. The one exception is the repo
  auto-delete on merge (§6).
