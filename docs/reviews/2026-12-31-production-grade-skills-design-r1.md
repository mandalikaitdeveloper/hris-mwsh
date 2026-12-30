# Review: production-grade skills, DESIGN, round 1

- Reviewed commit: `000d1b8`, the whole set of skills and core documents, in nine slices
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only (chosen by the owner, 2026-12-31)
- Author: Claude Code
- Not in the target: the third-party skill `sap-fiori` and vendored libraries
- Result: REVISE. No high finding, eight medium, two low

## Slice core: REVISE

```text
Verdict: REVISE  
Summary: Fast and Bug plans require an executor choice, but plan minis are forced inline. Choosing another executor leaves no defined path to continue.

Findings:
- id: F1
  severity: medium
  rule: -
  path: docs/ai-development-flow.md:203-205
  evidence: Plan stop asks user to choose `Main executor`, and says the plan mini runs in mode 1. The executor rule at lines 218-224 allows an executor other than this session and maps that case to `orca` or `cli`. But `.agents/prompt-execution.md:26-30` says a plan mini has no `Transport` line and runs inline, while `.agents/prompt-brainstorming.md:4-5` says Fast and Bug use no pipeline. Scenario: user selects another executor at the Plan stop → current session cannot execute, and no defined alternate path exists for the plan mini.
  fix: Define how Fast and Bug work proceeds when user selects another executor, or constrain the Plan stop’s executor choice to the current session.

Coverage: `AGENTS.md`; `CLAUDE.md`; `GEMINI.md`; `POLICY.md`; `docs/ai-development-flow.md`; `docs/team.md`; `docs/product-context.md`; `docs/architecture/0001-stack.md` through `docs/architecture/0013-merge-without-remote.md`; `.agents/prompt-brainstorming.md`; `.agents/prompt-execution.md`; `.agents/prompt-pipeline.md`; `.agents/prompt-review.md`; `.agents/prompt-uat-explore.md`.

Limitations: Did not read files outside requested slice or inspect application code, per review scope.
```

Dispositions:

- F1: accepted. Flow §5, `prompt-execution.md`, and `feature-execute` now define the hand-over of a plan mini to the session of its executor.

## Slice process: REVISE

```text
Verdict: REVISE  
Summary: Two medium findings block reliable workflow execution: lessons skill uses a forbidden runtime, and branch cleanup conflicts with Orca worktree rules.

Findings:
- id: F1
  severity: medium
  rule: -
  path: .agents/skills/lessons-learned/SKILL.md:20-23, 41, 72
  evidence: Skill commands use `node`; `AGENTS.md:99-100` says “Never ... node.” Scenario: agent follows lessons setup or checks → runs a command forbidden by repo rules.
  fix: Use `bun` for lessons commands and align worker allowlists with required lessons checks.
- id: F2
  severity: medium
  rule: -
  path: .agents/skills/branch-finish/SKILL.md:192-194; .agents/skills/orchestrator/references/transports.md:28-30
  evidence: Branch cleanup says `git worktree remove <path>`; Orca transport says use `orca worktree rm --worktree id:<id> --json`, “not `git worktree remove`.” Scenario: cleanup runs under Orca → prescribed command contradicts transport rule.
  fix: Branch cleanup by harness; use Orca worktree removal under Orca and Git removal under CLI.

Coverage: Read to end: `.agents/skills/branch-finish/SKILL.md`, `.agents/skills/bug-fix/SKILL.md`, `.agents/skills/design-board/SKILL.md`, `.agents/skills/feature-context-load/SKILL.md`, `.agents/skills/feature-design/SKILL.md`, `.agents/skills/feature-discovery/SKILL.md`, `.agents/skills/feature-discovery/references/coverage.md`, `.agents/skills/feature-discovery/references/sources.md`, `.agents/skills/feature-execute/SKILL.md`, `.agents/skills/feature-plan/SKILL.md`, `.agents/skills/feature-plan/references/plan-checks.md`, `.agents/skills/feature-plan/templates/plan-mini.md`, `.agents/skills/feature-plan/templates/plan.md`, `.agents/skills/github-tracking/SKILL.md`, `.agents/skills/lessons-learned/SKILL.md`, `.agents/skills/module-documentation/SKILL.md`, `.agents/skills/module-documentation/templates/README.md`, `.agents/skills/module-documentation/templates/api.md`, `.agents/skills/module-documentation/templates/data.md`, `.agents/skills/module-documentation/templates/flow.md`, `.agents/skills/module-documentation/templates/ui.md`, `.agents/skills/orchestrator/SKILL.md`, `.agents/skills/orchestrator/references/review-loop.md`, `.agents/skills/orchestrator/references/roster.md`, `.agents/skills/orchestrator/references/transports.md`, `.agents/skills/orchestrator/references/worker-spec.md`, `.agents/skills/orchestrator/references/worktree-env.md`, `.agents/skills/start-feature/SKILL.md`.
Limitations: Did not execute scripts, permission probes, or external CLI commands.
```

Dispositions:

- F1: accepted. Every command of the skill and of the script text runs with `bun`; the script still reads an older `node` block.
- F2: accepted. `branch-finish` §7 names the command per harness.

## Slice be-rules: APPROVED

```text
Verdict: APPROVED
Summary: No actionable findings. HEAD matches reviewed commit.

Findings:
- none

Coverage: `.agents/skills/backend-dev-flow/SKILL.md`; `.agents/skills/backend-dev-flow/references/anti-patterns.md`; `.agents/skills/backend-dev-flow/references/app-and-state.md`; `.agents/skills/backend-dev-flow/references/audit-log.md`; `.agents/skills/backend-dev-flow/references/bootstrap.md`; `.agents/skills/backend-dev-flow/references/cross-module.md`; `.agents/skills/backend-dev-flow/references/dependencies.md`; `.agents/skills/backend-dev-flow/references/errors.md`; `.agents/skills/backend-dev-flow/references/platform-data.md`; `.agents/skills/backend-dev-flow/references/platform-request.md`; `.agents/skills/backend-dev-flow/references/rules.md`; `.agents/skills/backend-dev-flow/references/rules/api.md`; `.agents/skills/backend-dev-flow/references/rules/architecture.md`; `.agents/skills/backend-dev-flow/references/rules/data.md`; `.agents/skills/backend-dev-flow/references/rules/go-code.md`; `.agents/skills/backend-dev-flow/references/rules/jobs.md`; `.agents/skills/backend-dev-flow/references/rules/owasp.md`; `.agents/skills/backend-dev-flow/references/rules/security.md`; `.agents/skills/backend-dev-flow/references/rules/testing.md`; `docs/architecture/0014-business-time.md`; `docs/architecture/0015-company-of-an-employee-session.md`; `docs/architecture/0016-sensitive-columns.md`; `docs/architecture/0017-log-of-reads.md`; `docs/architecture/0018-observability.md`.

Limitations: Static DESIGN review only. No application code exists to execute; Go and dependency claims not independently rebuilt here.
```

## Slice be-data: REVISE

```text
Verdict: REVISE  
Summary: Employee HTTP test template misses required access tests for several registered operations. This leaves backend rule T02 uncovered.

Findings:
- id: F1
  severity: medium
  rule: T02
  path: .agents/skills/backend-module/templates/06-tests.md:529
  evidence: Employee routes register list, get, create, update, suspend, bulk suspend, and profile in `templates/05-handlers-routes.md:176-220`. HTTP examples test access only for suspend and profile at `06-tests.md:529-558`; no 401/other-audience/403 checks cover list, get, create, update, or bulk suspend.
  fix: Add an access test covering every employee operation, including bulk suspend.

Coverage: `AGENTS.md`; `.agents/skills/backend-database/SKILL.md`; `.agents/skills/backend-database/references/{large-tables,performance,queries,schema-design,soft-delete,time-and-history,troubleshooting}.md`; `.agents/skills/backend-endpoint/SKILL.md`; `.agents/skills/backend-endpoint/references/{bulk-action,domain-action-example}.md`; `.agents/skills/backend-jobs/SKILL.md`; `.agents/skills/backend-jobs/references/{long-running,module-jobs,schedules,setup,transactional-jobs}.md`; `.agents/skills/backend-module/SKILL.md`; `.agents/skills/backend-module/templates/{01-migration-queries,02-errors-dto,03-repository,04-service,05-handlers-routes,06-tests}.md`

Limitations: Did not execute template examples or tests; workspace has no application code to compile.
```

Dispositions:

- F1: accepted. `06-tests.md` has one access test with a row for each `/hr` operation of the module. Compiled and passed on PostgreSQL 18.

## Slice be-gates: REVISE

```text
Verdict: REVISE  
Summary: HEAD matches reviewed commit. Two medium findings: password parameter changes can reject every existing hash, and race-test guidance requires one success for unrelated calls.

Findings:
- id: F1
  severity: medium
  rule: -
  path: .agents/skills/backend-auth/references/implementation.md:136-140
  evidence: Comment says “A change of them reads the old ones here and hashes again at sign-in.” But `decode` accepts only `params()`; when parameters change, an old stored hash fails the prefix check and sign-in returns an error.
  fix: Parse stored parameters from each hash, verify supported old formats, then rehash after successful sign-in. Otherwise document a safe migration path and remove the unsupported claim.
- id: F2
  severity: medium
  rule: T07
  path: docs/testing/api-integration.md:36
  evidence: Race row requires “exactly one success, the others 409” for all race tests. Ten concurrent valid requests on distinct records should all succeed; this rule would reject correct behavior. T07’s referenced example is contention for one shared balance.
  fix: Scope the one-success expectation to competing calls on the same resource. For independent calls, require the operation’s expected success count and invariant.

Coverage: `.agents/skills/backend-auth/SKILL.md`; `.agents/skills/backend-auth/references/implementation.md`; `.agents/skills/backend-code-review/SKILL.md`; `.agents/skills/backend-code-review/references/gate-protocol.md`; `.agents/skills/backend-security-review/SKILL.md`; `.agents/skills/backend-testing/SKILL.md`; `.agents/skills/backend-testing/references/external-io.md`; `.agents/skills/backend-testing/references/http-helpers.md`; `.agents/skills/backend-testing/references/integrity.md`; `.agents/skills/backend-verify/SKILL.md`; `docs/conventions/operations.md`; `docs/conventions/privacy.md`; `docs/conventions/testing-policy.md`; `docs/testing/api-integration.md`; `docs/testing/k6.md`; `docs/testing/ci.md`; `docs/testing/README.md`.

Limitations: No application code exists, so application behavior and executed gates were not checked.
```

Dispositions:

- F1: accepted. `decode` reads the parameters from the stored text, and `verify` reports `stale`. New test: a hash with old parameters signs in and is stale.
- F2: accepted. The race row names calls that compete for one record or balance.

## Slice fe-rules: APPROVED

```text
Verdict: APPROVED
Summary: No high or medium findings. All listed files were read to the end at reviewed commit; checked relevant claims against backend rules and example app.

Findings:
- none

Coverage: `.agents/skills/frontend-dev-flow/SKILL.md`; `.agents/skills/frontend-dev-flow/references/{anti-patterns,architecture,performance,pwa,react,reliability,rules}.md`; `.agents/skills/frontend-api-client/SKILL.md`; `.agents/skills/frontend-auth/SKILL.md`; `.agents/skills/frontend-code-review/SKILL.md`; `.agents/skills/frontend-forms/SKILL.md`; `.agents/skills/frontend-route/SKILL.md`; `.agents/skills/frontend-route/references/list-modes.md`; `.agents/skills/frontend-security-review/SKILL.md`; `.agents/skills/frontend-testing/SKILL.md`; `.agents/skills/frontend-verify/SKILL.md`

Limitations: No external library documentation or runtime verification checked. Backend and example cross-checks used files at reviewed commit.
```

## Slice fe-example: APPROVED

```text
Verdict: APPROVED  
Summary: No evidenced high or medium findings. Template behavior matches reviewed frontend rules.

Findings:
- None.

Coverage: All listed files, read to EOF.

Limitations: No tests or builds run; review covered only DESIGN-stage files and repository rule comparisons.
```

## Slice ui: APPROVED

```text
Verdict: APPROVED  
Summary: One low-severity Indonesian UI wording inconsistency. No high or medium findings.

Findings:
- id: F1
  severity: low
  rule: DS-W06
  path: .agents/skills/file-upload/SKILL.md:56
  evidence: The button says “Pilih File,” while ux-writing.md:28 maps “file” to “berkas” and its closed loan-word list at lines 35–36 does not include “file.”
  fix: Change the label to “Pilih Berkas.”

Coverage: AGENTS.md; docs/DESIGN.md; .agents/skills/export-csv/SKILL.md; .agents/skills/export-csv/references/table-report.md; .agents/skills/file-upload/SKILL.md; .agents/skills/file-upload/references/backend.md; .agents/skills/frontend-design/SKILL.md; .agents/skills/frontend-design/references/actions-and-messages.md; .agents/skills/frontend-design/references/component-map.md; .agents/skills/frontend-design/references/dashboard.md; .agents/skills/frontend-design/references/floorplans.md; .agents/skills/frontend-design/references/list-and-table.md; .agents/skills/frontend-design/references/object-and-form.md; .agents/skills/frontend-design/references/ux-writing.md; .agents/skills/frontend-ui/SKILL.md; .agents/skills/frontend-ui/references/data-table.md; .agents/skills/import-pipeline/SKILL.md; .agents/skills/import-pipeline/references/csv.md; .agents/skills/import-pipeline/references/frontend.md; .agents/skills/live-updates/SKILL.md; .agents/skills/live-updates/references/sse-backend.md; .agents/skills/live-updates/references/sse-frontend.md; .agents/skills/live-updates/references/stale-data.md; .agents/skills/print-report/SKILL.md; .agents/skills/rbac/SKILL.md; .agents/skills/rbac/references/backend.md; .agents/skills/rbac/references/frontend.md; docs/architecture/0019-session-end-with-an-open-form.md; docs/architecture/0020-client-errors-and-web-vitals.md; docs/architecture/0021-digits-font.md; .agents/skills/module-documentation/templates/ui.md; docs/testing/browser-ui.md

Limitations: No runtime or application-code checks; application code is not in this review stage.
```

Dispositions:

- F1: accepted. "Pilih Berkas", and the same word in the import wizard.

## Slice scripts: REVISE

```text
Verdict: REVISE  
Summary: Three checks accept unsafe or out-of-scope inputs. Skill-reference detection also misses several skill names.

Findings:
- id: F1
  severity: medium
  rule: -
  path: scripts/check-agent-refs.ts:102
  evidence: `existsSync(join(root, target))` accepts references outside repository. Scenario: `docs/a.md` contains `` `docs/../../outside.md` `` and that parent file exists; check reports no missing path.
  fix: Resolve target, then reject it unless resolved path stays inside `root`.

- id: F2
  severity: medium
  rule: -
  path: .agents/skills/frontend-verify/scripts/verify-greps.ts:49
  evidence: `statSync(path).isDirectory()` follows directory symlinks, then `walk(path)` recurses into target. A symlink under app `src/` to an external folder containing `.ts` files makes `readSources` read files outside repository.
  fix: Use `lstat` and skip symlink entries, or verify each resolved path stays inside target directory.

- id: F3
  severity: medium
  rule: -
  path: .claude/settings.json:26-27
  evidence: `"Bash(git add *)"` and `"Bash(git commit *)"` auto-allow arbitrary staging and commits. Scenario: `git add -A` and `git commit ...` on `main` can proceed despite AGENTS.md requiring agents never commit to `main`.
  fix: Require approval for broad `git add` and `git commit` commands, or constrain allowed forms and enforce branch checks before commit.

- id: F4
  severity: low
  rule: -
  path: scripts/check-agent-refs.ts:41
  evidence: `SKILL` only matches `backend-*`, `frontend-*`, and `feature-*`. Scenario: `` Load `design-bord`. `` passes although `design-board` is listed as a skill in AGENTS.md.
  fix: Match known skill-name references across all skill prefixes, then validate each name against discovered skills.

Coverage: AGENTS.md; .claude/settings.json; .gemini/settings.json; scripts/base-branch.test.ts; scripts/base-branch.ts; scripts/check-agent-refs.test.ts; scripts/check-agent-refs.ts; scripts/check-commit-msg.test.ts; scripts/check-commit-msg.ts; scripts/check-plan-gate.test.ts; scripts/check-plan-gate.ts; scripts/check-protected-branch.test.ts; scripts/check-protected-branch.ts; scripts/check-skill-descriptions.test.ts; scripts/check-skill-descriptions.ts; scripts/check-workflow.test.ts; scripts/check-workflow.ts; scripts/planned-paths.json; .agents/skills/backend-verify/scripts/backend-verify.test.ts; .agents/skills/backend-verify/scripts/backend-verify.ts; .agents/skills/backend-verify/scripts/check-backend-rules.test.ts; .agents/skills/backend-verify/scripts/check-backend-rules.ts; .agents/skills/design-board/scripts/render-board.test.ts; .agents/skills/design-board/scripts/render-board.ts; .agents/skills/frontend-verify/scripts/verify-bundle.test.ts; .agents/skills/frontend-verify/scripts/verify-bundle.ts; .agents/skills/frontend-verify/scripts/verify-greps.test.ts; .agents/skills/frontend-verify/scripts/verify-greps.ts; .agents/skills/github-tracking/scripts/gh.test.ts; .agents/skills/github-tracking/scripts/gh.ts

Limitations: Tests and runtime probes not run; review based on source inspection only.
```

Dispositions:

- F1: accepted. A path that leaves the repo is reported; test added.
- F2: accepted. The walk reads entry types and follows no symlink; test added.
- F3: accepted in part. A bulk `git add` now asks. `git commit` stays allowed: a permission pattern cannot see the branch, a local commit is reversible, and `branch-finish` §1 with the merge rule of `POLICY.md` refuses work on `main` (flow §8.2: no hooks).
- F4: accepted. An order to load a skill is checked for every prefix; test added.
