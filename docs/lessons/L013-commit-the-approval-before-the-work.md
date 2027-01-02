# L013 — The approval of a plan was committed after the work that it allows

Date: 2027-01-02 · Area: process · Source: failed check · Status: active
Keywords: plan gate, check:plan-gate, approval, execution mode, commit order, CI, two plans, branch-finish

## Symptom

`check:plan-gate` failed at the finish of a branch. Three commits changed a script list, a convention, and a skill before an approval stood in the plan.
The commits were pushed and reviewed, so nobody could repair their order.

## Cause

The user had approved each one. The agent committed the work with the approval, or before it. A second open plan on the same
branch also closed the gate for the first plan. The check ran only at the finish.

## Rule

Commit the approval of a plan alone, before the work, and run `check:plan-gate` before each push.

## Guard

`docs/ai-development-flow.md` §5 → Plan gate, and the same check in CI.

## Evidence

Commits 76cafad, 08db754, and a066736 of `feature/work-location`, and the rows in `EXCEPTIONS` of `scripts/check-plan-gate.ts`.
