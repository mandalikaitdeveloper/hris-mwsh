# Plan mini: production-grade skills

- Job: docs · Branch: `docs/production-grade-skills` · Tier: Fast by job type, with a larger scope named by the owner
- Plan approved: owner, 2026-12-31, by direct instruction in the conversation ("Sebelum ke codebase kita coba update")
- Main executor: this session, with subagents for T4 and T5

## Brief

The owner wants the skills ready for production work before the first code: a live browser test under Orca, stronger
backend, database, and frontend standards, clear business wording in the UI, and no gap in the skill set.

## Design

1. Under the harness `orca`, the live Orca browser replaces Playwright for each browser check. Playwright stays the default elsewhere.
   The runner there is always Claude Haiku with effort `high` (owner, 2026-12-31).
2. Row level security stays. A search uses operators that PostgreSQL can use in an index under a policy.
3. A rule enters a catalog only when it prevents a named failure of this product, and has a check or a review step.
4. The UX skill `sap-fiori` joins as guidance below `docs/DESIGN.md` and `frontend-design`.

Coverage: docs, skills, and their scripts only. No application code.

## Tasks

| ID | Task | Verification |
|---|---|---|
| T1 | Live Orca browser: browser playbook, 7b prompt, UAT template, ADR 0012, FQ06, flow | Commands run against a real page |
| T2 | `lessons-learned` without a link to an account | `check:lessons`, grep |
| T3 | `sap-fiori` with a project adapter | `check:refs`, `check:skills` |
| T4 | Backend, database, and operations standards; search under row level security | Compiled examples, `check:refs` |
| T5 | Frontend standards and Indonesian business wording | Tests of the example, `check:refs` |
| T6 | Cross-read and final checks | `AGENTS.md` → Definition of done (docs, skills, scripts) |

## Record

- Search under row level security, PostgreSQL 18, 60 000 rows per Company, 3 Companies: `ILIKE` on a rare text 54 ms; word
  prefix on an indexed terms table 0.12 ms; a common word prefix 28 ms.
- Orca browser 1.4.327: isolated profile, phone viewport with touch, fill, click, offline on and off, screenshot, console,
  and network worked on a local page.
- Owner decisions of 2026-12-31: ADR 0019, 0020, and 0021 accepted; "HR perusahaan Anda" is the contact in every help text.
- Checks on the final state: 236 script tests, `check:refs`, `check:skills`, `check:workflow`, `check:lessons`; example app type check, 47
  tests, and build. Go templates: compiled, linted, and tested on PostgreSQL by the T4 subagent.
- Review by another model family: Codex `gpt-6-luna`, effort medium, read-only CLI (owner, 2026-12-31). Records:
  `docs/reviews/2026-12-31-production-grade-skills-design-r<n>.md`.
- Merge: the owner approved the local merge into `main` in advance, for the case that the review is `APPROVED` (2026-12-31).
- Review result: APPROVED in round 3 (`0ed01eb`). Rounds 1 and 2 had ten medium and two low findings; one was rejected with a reason.
- Known deviation: `check:plan-gate` fails on `3e71cad`, because this plan and the first change share one commit. The owner had ordered
  the work directly (flow §5). The history stays as reviewed.
- UAT: n/a — no screen changed. Lessons: none — the deviation above has its check already.
