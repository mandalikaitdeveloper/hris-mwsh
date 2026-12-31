# CODE review, round 1: sign-in screens

Reviewed commit: `d8ab961` (slice 1-api: an earlier commit with the same `apps/api`) · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Eight slices at the same time. Generated files were not a target.

Verdict of the round: REVISE (one medium finding, rejected with evidence; three low findings accepted)

## Slice 1-api

Verdict: APPROVED
Summary: No open high or medium findings. Seed safety, recovery-code handling, session answers, and relevant callers/tests match documented rules.

Findings:
- none

Coverage: Read to end: `AGENTS.md`; `docs/modules/auth/{README.md,ui.md,flow.md,api.md}`; `docs/architecture/{0022*,0023*,0019*,0010*}`; `.agents/skills/backend-dev-flow/references/rules.md`; all 13 requested Go files; plan and security record.
owasp.md: Idempotency—no finding; race conditions—no finding; N+1—no finding; checked, not found—OWASP-A01–A10 and API1–API10; SSRF and unsafe API consumption are n/a because this slice fetches no request-supplied or external URLs.

Limitations: Did not run tests, per instruction. No live database or browser behavior checked.

**Disposition:** no finding.

## Slice 2-core

Verdict: APPROVED
Summary: One low-severity FD13 retry issue remains. No high or medium findings.

Findings:
- id: F1
  severity: low
  rule: FD13
  path: packages/web-core/src/query-client.ts:19
  evidence: A query that throws any non-`AppError` is retried twice. For example, a query function’s unexpected `TypeError` triggers three calls before failure. FD13 permits retries only after `no_connection`; current test covers that case but not other errors.
  fix: Retry only when `cause` is `AppError` with code `no_connection`.

Coverage: All 57 listed slice files read to EOF (5 api-client, 52 web-core); required docs, ADRs, frontend rules, DESIGN, and plan notes and criteria read. `owasp.md` (one-line exception): Idempotency n/a, approved S11; races not found, no state-changing check-then-act in slice; N+1 not found, no per-row API calls or list implementation; OWASP-A01–A10 and API1–API6, API8–API10 checked, not found; API7 n/a, no user-supplied URL fetch.
Limitations: Tests and browser/UAT not run, per instruction.

**Disposition:** F1 accepted.

## Slice 3-ui

Verdict: APPROVED
Summary: No high or medium findings in shared UI components or lint/build setup. Checked component callers, tests, relevant design rules, and security review dispositions.

Findings:
- None.

Coverage: All 37 slice files read to EOF; required module and architecture docs read; relevant `docs/DESIGN.md` rules checked. `owasp.md`: Idempotency, race conditions, and N+1 not found; OWASP-A01 to A10 and API1 to API10 not found in this UI and setup slice.
Limitations: No tests run, per instruction. No browser or visual checks performed.

**Disposition:** no finding.

## Slice 4-hr-frame

Verdict: APPROVED
Summary: No high or medium findings. Switch wait screens miss required page headings; impact limited to accessibility.

Findings:
- id: F1
  severity: low
  rule: DS-F06
  path: apps/hr-web/src/features/session/components/switch-card.tsx:9
  evidence: Directly open `/switch/send` or `/switch/receive`; while the handoff runs, screen shows status paragraph but no `h1`. `switch-pages.test.tsx` checks status and navigation, not heading presence.
  fix: Render wait text as the page’s `h1`; add heading assertion to switch page tests.

Coverage: All 38 listed slice files read to end. Required docs read. `owasp.md` by exception: Idempotency not found (approved S11 exception); race conditions not found (one-use API key and cookie state checked); N+1 not found (no lists or per-row calls); checked, not found: OWASP-A01 to A10, API1 to API10.

Limitations: No tests or runtime checks run, per instruction. Other slices not reviewed.

**Disposition:** F1 accepted, for both apps.

## Slice 5-hr-signin

Verdict: APPROVED
Summary: No open high or medium findings. Static review found no actionable defects in this slice.

Findings: none

Coverage: All 33 listed slice files read to the end. OWASP (`.agents/skills/backend-dev-flow/references/rules/owasp.md`): Idempotency not found; approved S11 exception and retry behavior checked. Race conditions not found; API locking and existing parallel tests checked. N+1 not found; no per-row calls. Checked, not found: OWASP-A01 to OWASP-A10, API1 to API6, API8 to API10. API7: n/a, no user-provided request address is fetched.

Limitations: No tests or runtime checks run. Author-provided browser evidence was not independently verified.

**Disposition:** no finding.

## Slice 6-hr-shell

Verdict: APPROVED
Summary: No high or medium findings. One low-severity race can restore an older last-used Company after rapid navigation.

Findings:
- id: F1
  severity: low
  rule: BR34
  path: apps/hr-web/src/components/layout/context-gate.tsx:13
  evidence: Visit Company A, navigate quickly to Company B, and let B’s `rememberContextFn` response arrive first. If A’s slower response arrives last, its `Set-Cookie` can overwrite B’s choice. Next sign-in opens A instead of last-used B. The existing test checks one visit only.
  fix: Serialize context writes or guard cookie updates against stale navigation requests.

Coverage: Read to end: AGENTS.md (provided in prompt); docs/modules/auth/README.md, ui.md, flow.md, api.md; docs/architecture/0022-sign-in-and-rights.md, 0023-change-between-web-apps.md, 0019-session-end-with-an-open-form.md, 0010-sessions.md; .agents/skills/frontend-dev-flow/references/rules.md; docs/DESIGN.md; docs/plans/2026-12-31-sign-in-screens.md; docs/reviews/2026-12-31-sign-in-screens-security.md; every file listed for slice `6-hr-shell`; callers and shared helpers `packages/web-core/src/end-session.ts`, `session-watch.ts`, `tab-sync.ts`, and `apps/hr-web/src/server/session.ts`.
Coverage (owasp.md): Idempotency: not found; module-approved exception applies, and this slice has no S11 mutation. Race conditions: found, F1 (stale context cookie write). N+1: not found; no per-row reads or API calls. Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except A07 and API4 dispositions already recorded in security review; no new evidence here. API7 and API10: n/a, no request address is fetched.
Limitations: No tests or browser checks run, per instruction. Static review only; the owner’s desktop-only QA and UAT remain outside this review.

**Disposition:** F1 accepted: the later visit cancels the earlier write.

## Slice 7-emp-frame

Verdict: REVISE
Summary: [Certain] Employee-app switch can leave old session active when its sign-out fails. Test explicitly accepts that result, against AB16.

Findings:
- id: F1
  severity: medium
  rule: AB16, OWASP-A07
  path: apps/employee-web/src/features/session/session.server.ts:42
  evidence: During app switch, handoff creates new session before `endOlderSession` tries to revoke old one. If revocation returns an error or loses its answer, helper catches it and switch still writes new cookie. Old API session remains active if revocation did not commit; browser now reports successful switch while old session was not ended. `switch.functions.test.ts` explicitly expects switch success on sign-out failure.
  fix: Do not complete switch until old-session revocation is confirmed. Handle uncertain revocation so switch cannot leave two live sessions.

Coverage: Read all 52 listed slice files to their last line, plus AGENTS.md, auth README/ui/flow/api, ADRs 0022, 0023, 0019, 0010, frontend rules, DESIGN.md, plan, and security record. owasp.md: checked idempotency, races, N+1, OWASP-A01–A10 and API1–API10; F1 found under OWASP-A07, remaining rows not found or not applicable.
Limitations: No tests or browser checks run, per instruction. No live API behavior independently verified.

**Disposition:** F1 rejected. The old token lives in the replaced HttpOnly cookie only, and the API stores its hash. After the change nobody holds it, so the session cannot be used and ends by its idle time. No second person gets into a session, which is what AB16 forbids. To stop the change would lock the new person out because of a session that is not theirs, and the older one would stay in the browser: the worse result. ADR 0023 now says so.

## Slice 8-emp-pages

Verdict: APPROVED
Summary: No high or medium findings. Auth boundaries, one-time handoff, account-change cleanup, lost-answer handling, and slice tests align with reviewed contracts.

Findings:
- none

Coverage: All 45 listed slice files read to EOF; required docs reviewed. `.agents/skills/backend-dev-flow/references/rules/owasp.md`: idempotency not found (approved S11 exception); races not found; N+1 not found; OWASP-A01–A10 and API1–API10 not found (API7: no user-controlled URL fetch).
Limitations: No tests or independent browser/UAT run performed. Author-reported verification accepted as supplied.

**Disposition:** no finding.
