# PLAN review, round 1: the shared data table

Commit: `de7534f` · Date: 2027-01-02 · Reviewer: Codex CLI under Orca, `gpt-6-luna`, effort medium · Author: Claude Code

Verdict: REVISE. The plan has ownership and verification gaps against the checklist of `feature-plan`.

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| P1 | medium | The tests of `cmd/seed` and of `organization` that count keys have no owner task | accepted: T1 owns and runs them (N7). They count from the registry, so no number changes |
| P2 | medium | No named test for the order across pages (AC6) | accepted: N3 |
| P3 | medium | T5 and T6 change `packages/ui` without a type check of both apps | accepted: T5, T6, T7 |
| P4 | low | The grep of T9 is not named as the test of AC1 | accepted: T9, N8 with a planted hit |
| P5 | low | `packages/ui/test/status-stepper-tree.test.tsx` uses the `Table` parts and has no task | accepted: T5 |
| P6 | low | The `fe` track does not name its app | accepted: `hr-web` |

Coverage: `AGENTS.md`, the plan, ADR 0028, the rules of `feature-plan`, `plan-checks.md`, greps of callers and key counts. No test ran, as asked.
