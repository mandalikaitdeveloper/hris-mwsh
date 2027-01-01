# Review: CI workflow, round 1

Reviewed commit: `aec5ac9` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only (`codex exec -s read-only`, the owner's choice) ·
Plan: [CI workflow](../plans/2027-01-01-ci-workflow.md)

Verdict: REVISE
Summary: CI omits one required local backend gate step for API-only changes. No other confirmed findings.

Findings:
- id: F1
  severity: medium
  path: .github/workflows/ci.yml:93-94
  evidence: API-only paths set `api=true, web=false` in `scripts/ci-changes.ts:17`. Then `api-static` skips `web` via `--skip test,web`, while `web` job skips because its condition requires `web == 'true'` (`ci.yml:134-136`). Local backend gate still requires `bun turbo run check --filter=...@hris/api` (`AGENTS.md:313`).
  fix: Run backend gate `web` step for API-only changes, or add equivalent check to `api-static`.
Coverage: Read both required plan and ADR in full; diff; CI and audit workflows; path filter and tests; workflow tests; CI docs; POLICY merge rules; backend verification script; relevant testkit database code and environment references.
Limitations: Did not run tests, CI, Git commands, or verify external action pins.

## Dispositions

- F1: rejected as a gap, accepted for the docs. No web app and no package reads a file of `apps/api` except `openapi.json`
  (`packages/api-client/scripts/generate.ts:51`), and none depends on `@hris/api`. So a change of API code can break the
  web types only through that file. When it changed, `neededJobs` sets `web=true`. When the code changed the contract but
  the file is old, the contract step of `api-static` fails. `docs/testing/ci.md` now names this difference and its reason.
