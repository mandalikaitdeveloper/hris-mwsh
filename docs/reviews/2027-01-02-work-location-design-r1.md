# DESIGN review, round 1: work locations

Commit: 690e9b783cd02ff64c8b16624031414efdb31c4e · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, two slices ·
Author: Claude Code · Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE (both slices)

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| 1-F1 | medium | S14: the delete has an own key but no reason (`docs/modules/location/README.md:172`) | rejected as a change, accepted as a gap in the text. The delete reaches only a row that nothing uses. `organization` deletes an unused Division without a reason (`docs/modules/organization/api.md`). The SOP row now states the exception |
| 1-F2 | medium | S21: no host allowlist, no check of the resolved address, no redirect rule in the module docs | accepted: ADR 0028 → Outbound address, AB5 |
| 2-F1 | medium | S21: the same gap in ADR 0028 | accepted: the same fix |

The author added AB6 (S23) in the same batch.

Coverage of the reviewers: every module doc file, ADR 0028, `docs/product-context.md`, ADR 0009, 0014, 0025, the backend rules D10 to D21, H01 to H08, and
S01 to S27, the frontend rules FA, FD, and FS, `docs/DESIGN.md`, `apps/hr-web/src/start.ts`, and `service_structure.go`.
Limitations: static review of documents; nothing is built.
