# 0012 UAT phase and its evidence

Status: Accepted 2026-12-30

## Context

A code review does not show that a screen works for a person. Evidence in `/tmp/` gets lost.

## Decision

1. **Phase.** UAT runs after the CODE review is `APPROVED` and before the merge. It applies to a job that
   changes a route, screen, form, or user flow. Every other job records `UAT: n/a — <reason>`.
2. **Three layers.** 7a: scripted cases, each with its `ACn` tag. 7b: an exploratory
   run by a new subagent that never sees the diff. 7c: the user's sign-off, part of the end stop.
3. **Browser.** Under the harness `orca` with a desktop, the live Orca browser runs 7a and 7b. Elsewhere, Playwright
   does. Reason: the user can watch, and one tool serves both layers. The runner in the Orca browser is always Claude
   Haiku with effort `high` (owner, 2026-12-31).
4. **Environment.** One throwaway database with `_uat_` in its name and one Redis index.
5. **Evidence.** The report and PNG screenshots are committed in `docs/uat/`, with synthetic employees only.
   Traces, HTML reports, and JSON stay in `.uat/`: a trace holds cookies and typed values.
6. **Failures.** A failed case or an accepted finding goes back to the builder through `bug-fix`. Only the
   affected cases run again.

The recipe is `docs/testing/browser-ui.md` → UAT phase.

## Consequences

- A UI job takes longer: one UAT run plus the reruns.
- A run in the Orca browser leaves a case table, not a test file. CI cannot repeat it. When CI exists, decide which
  flows also get a Playwright test.

## Revisit when

- A staging environment exists. UAT then checks a release build there.
