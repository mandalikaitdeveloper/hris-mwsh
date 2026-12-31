# CODE review, round 2: sign-in screens

Reviewed commit: `58f3966` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Two slices at the same time: the change since round 1 (`d8ab961`).

Verdict of the round: APPROVED (no high or medium finding, two low ones)

## Slice 1-packages-hr

Verdict: APPROVED
Summary: No high or medium findings. One low BR34 race remains across browser tabs.

Findings:
- id: F1
  severity: low
  rule: BR34
  path: apps/hr-web/src/components/layout/context-gate.tsx:18
  evidence: Open Company A in one tab, then Company B in another. Each tab has its own QueryClient, so mutation scope does not serialize these writes across tabs. If A’s slower response sets its cookie last, next sign-in opens A although B was visited later. The new test covers only one QueryClient.
  fix: Coordinate remembered-context writes across tabs or prevent stale writes from replacing newer context.

Coverage: Read to end: all 42 listed slice files; required docs and review dispositions. OWASP: Idempotency n/a; race conditions found (F1); N+1 not found (no per-row query or API calls); checked, not found: OWASP-A01–A10, API1–API10.
Limitations: No tests, browser/UAT, or runtime contrast and reflow checks, per instruction.

**Disposition:** F1 accepted as a known limit, no change. Two tabs that open two Companies within the same second can store the older one. The next sign-in then opens a Company that the person may use, and one click changes it. A lock across tabs costs more than it gives.

## Slice 2-employee

Verdict: APPROVED
Summary: No high or medium findings. Round 1 heading fix confirmed; AB16 rejection remains supported by current code and ADR 0023.

Findings:
- id: F1
  severity: low
  rule: DS-A01
  path: apps/employee-web/src/features/session/components/sign-in-form.tsx:46
  evidence: Submit wrong credentials; both fields get `aria-invalid=true` with empty messages. `useFieldAria` then provides no `aria-describedby`, so focusing either invalid field gives no associated error text. The form alert is not linked to either field.
  fix: Associate generic credential error text with both invalid fields, or link both fields to shared error text.

Coverage: All 28 listed slice files read to EOF; also read AGENTS.md, auth ui.md, DESIGN.md, ADR 0023, frontend rules, and current session/switch server code for AB16. `.agents/skills/backend-dev-flow/references/rules/owasp.md`: Idempotency not found; race conditions not found; N+1 not found; checked, not found: OWASP-A01–A10, API1–API10.
Limitations: No tests or browser/UAT checks run, per instruction. No live service-worker behavior checked.

**Disposition:** F1 accepted, for both apps: the two fields name the shared message through `aria-describedby`.
