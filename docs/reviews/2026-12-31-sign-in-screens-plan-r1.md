# PLAN review, round 1: sign-in screens

Reviewed commit: `5acfb46bc9a348dc5d438cd9d67c204db18c66e4` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: REVISE
Summary: Plan leaves required criterion and abuse coverage unassigned, gives two tracks ownership of one path, and starts UI work before contract lock. Environment forwarding and README status also need coverage.

Findings:
- id: F1
  severity: medium
  rule: `plan-checks.md` §Tests
  path: docs/plans/2026-12-31-sign-in-screens.md:34-40
  evidence: No task verification maps AC33, AC34, AC43, AC50, AC56, or AB17 to a named failing test or rendered check. Generic later UAT does not satisfy plan-checks’ per-criterion mapping. These cover session-end behavior, uniform no-role sign-in response, handoff reauthentication, help copy, and shared-computer storage.
  fix: Add each case to owning task verification with named tests or rendered UAT checks; include AB17 storage and Back-button checks.
- id: F2
  severity: medium
  rule: `plan-checks.md` §Ownership and `feature-plan` §Ownership rules
  path: docs/plans/2026-12-31-sign-in-screens.md:27,42
  evidence: T0 and T15 both list `scripts/planned-paths.json`. Flow §2.3 requires removing built paths from this file, so setup and docs tracks can write same path.
  fix: Assign file to one track and make other task depend on that owner’s update.
- id: F3
  severity: medium
  rule: `feature-plan` §Task rules 2; `docs/ai-development-flow.md` §6.2
  path: docs/plans/2026-12-31-sign-in-screens.md:32,64
  evidence: T5 depends only on T0, and N10 schedules it beside T1/T2. T5 is frontend work; flow requires frontend work to wait for contract lock, which T2 completes.
  fix: Make T5 depend on T2 and update N10’s sequence.
- id: F4
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-sign-in-screens.md:27,58
  evidence: N7 requires `APP_NAME` and optional `APP_ICON_DIR` from environment. Current `turbo.json` `dev` passthrough list omits both; strict Turbo task env can hide them from app runtime. T0 owns `turbo.json`, but its verification does not check runtime forwarding.
  fix: Add both variables to relevant Turbo task environment configuration and verify app runtime receives deployment values.
- id: F5
  severity: low
  rule: -
  path: docs/plans/2026-12-31-sign-in-screens.md:42
  evidence: README.md:6 says apps are not built yet. T15’s owned paths omit root README, leaving that statement stale after this plan builds both apps.
  fix: Add README.md to T15 and update project state.

Coverage: Read plan to end; AGENTS.md and RTK.md; auth README.md, ui.md, api.md, flow.md; ADR 0023; docs/ai-development-flow.md §§5–7; feature-plan skill and plan-checks.md; frontend-dev-flow skill, rules.md, architecture.md, pwa.md; frontend-verify skill; docs/testing/browser-ui.md; turbo.json; scripts/planned-paths.json; example app file inventory and relevant architecture/PWA templates; API session DTO, handler, route, service, OpenAPI references.
Limitations: Did not run tests or render UI; did not read `.env`; did not inspect every source file in example app.

**Disposition:**

- F1: accepted. The table "Criteria and their proof" maps each criterion and abuse case.
- F2: accepted. T0 alone owns `scripts/planned-paths.json`.
- F3: accepted. T5 waits for the contract lock. The user asked for the same order: contract, then backend beside frontend.
- F4: accepted. N12 lists the variables; T0 passes them, T6 and T11 prove them.
- F5: accepted. T15 owns `README.md`.
