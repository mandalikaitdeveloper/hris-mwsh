# CODE review, round 3: API foundation and sign-in

Reviewed commit: `9825455014a66f7b4eafa65bf2cfad59b2daebd7` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Target: the delta since `84b6b28`, documents only.

Verdict: REVISE
Summary: Two medium gaps remain. D14 rule does not match Company permission checks in `changeTarget`, and QA records advance merge approval despite POLICY’s required end-stop approval.

Findings:
- id: F1
  severity: medium
  rule: D14
  path: .agents/skills/backend-dev-flow/references/rules/data.md:208
  evidence: `changeTarget` locks target Account, then `mayTouch` checks Company keys with `caller.Require`. Those keys came from `Authenticate` before this transaction. If caller’s Company role is revoked while request waits on target lock, stale keys can still authorize mutation.
  fix: Recheck caller’s current Company rights under a lock in the write transaction, with consistent lock order and race coverage; or narrow rule and lesson to checks the held lock protects.
- id: F2
  severity: medium
  rule: -
  path: docs/qa/2026-12-31-api-foundation-sign-in.md:72
  evidence: QA says user approved merge ahead. `POLICY.md:52` requires owner approval at merge and says earlier approval does not carry over. This review has no end-stop approval.
  fix: Mark merge approval pending until owner approves at end stop; record approval after it occurs.

Coverage: Read to end: `/tmp/api-foundation-sign-in/code-delta-r3.diff`; `.agents/skills/backend-dev-flow/references/rules/data.md`, `rules.md`, `owasp.md`; `docs/lessons/L001-right-checked-before-the-lock.md`, `docs/lessons/README.md`; `docs/plans/2026-12-31-api-foundation-sign-in.md`; `docs/qa/2026-12-31-api-foundation-sign-in.md`; `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r2.md`; four requested auth source files; `POLICY.md`, `docs/ai-development-flow.md`. `.agents/skills/backend-dev-flow/references/rules/owasp.md`: read to end; no OWASP row applies to document-only delta.

Limitations: Did not run tests or runtime checks, per instruction. Did not read `.env` or write to repository.

**Disposition:**

- F1: accepted, the text was too wide. The rule and the lesson now name the state that the lock protects. The code does not change: the keys of the caller
  are read once per request by design (ADR 0010, flow.md → Each request), and a revoke holds from the next request.
- F2: rejected. `POLICY.md` item 5 asks for the approval of the owner for this merge in the conversation. The owner gave it for this merge on
  2026-12-31, after round 1, and asked for no further question: "lanjut sampai gabung ke main ya tanpa perlu konfirmasi ke saya". The plan and the QA
  report now quote it. No approval of another merge is reused.
