# Review: rule check and the file order, round 1

Reviewed commit: `13f2962` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only (`codex exec -s read-only`, the owner's choice) ·
Plan: [bug report](../plans/2027-01-01-rule-check-file-order.md)

Verdict: APPROVED
Summary: Fix addresses root cause: handler lookup now filters by `*handlers` receiver, excluding same-named store methods. No high or medium findings open.
Findings: low — `.agents/skills/backend-verify/scripts/check-backend-rules.test.ts:243-250` — test relies on filesystem `readdir` order; it does not explicitly reverse or control order. If `handlers_hr.go` is last, pre-fix lookup can retain real handler and both assertions pass; if a store file is last, assertions fail. Fix: control sibling order in the test or inject ordered file input.
Coverage: Full `check-backend-rules.ts`; operations test block; L005; diff; handler receivers and `huma.Register` targets in auth, company, and organization modules. Reviewed other script checks for order-dependent pass/fail behavior; found none.
Limitations: Did not run tests, Git, or runtime file-order experiments, per instruction.

## Dispositions

- Low finding: accepted risk. The test has 20 files with the same function name, so the old code passes only when
  `handlers_hr.go` comes last of 21. The fixed code has no dependence on the order. The comment of the test now says so.
- Own finding of the author: the reviewed commit went in while `check:lessons` failed (a rule above 20 words). That is the
  mistake of L004. The next commit fixes the text, and round 2 covers it.
