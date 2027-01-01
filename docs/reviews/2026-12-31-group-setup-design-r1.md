# DESIGN review, round 1: Group setup

Reviewed commit: `6cda19f294ab79fa9318ad6840207a7199692886` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, three slices · Author: Claude Code

The reviewer wrote the third slice in Hindi. The text below summarizes the findings in English.

| Slice | Verdict |
|---|---|
| A: rights, data, locks, API of the organization | REVISE |
| B: screens of both modules | REVISE |
| C: Company, logo, file storage | REVISE |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| A-F1 | medium | S14 | The API table lets `account_setup:write` give a Jabatan with rights; the flow asks for `organization_setup:grant` | accepted: `organization/api.md` → Second check |
| B-F1 | medium | consumer rule | The list of Group roles has no Elements table | accepted: `organization/ui.md` → Group roles |
| B-F2 | medium | – | The matrix misses `account:access`, `account_setup:access`, `account_setup:reset_factor` | accepted: three rows |
| B-F3 | low | DS-O06 | No dialog for the removal of a logo | accepted |
| B-F4 | low | DS-W06 | "Admin Grup" in the UI text | accepted: "HR Grup" |
| B-F5 | low | DS-W05 | "Data tidak ditemukan" names no object | accepted |
| C-F1 | high | D16 | `file_uploads` names no policy | accepted: `company/data.md` → Data rules |
| C-F2 | medium | D09 | The setup summary reads each Company in turn | accepted in part: the exception was in the SOP decisions as T09; it now names D09 too |
| C-F3 | medium | S02 | No audit entry for four mutations | accepted: `company/flow.md` → Audit |
| C-F4 | medium | S11 | The start of an upload has no `Idempotency-Key` | rejected: S11 covers money, posted documents, and sending outside. A repeat makes a temporary row that a job removes, and the completion has one effect. The SOP decisions now say so |
| C-F5 | medium | H05 | A file that is too large is 422; the skill says 413 | accepted |
| C-F6 | medium | A07 | The storage port has no signed `PUT` | accepted: ADR 0024 names five calls |
| C-F7 | medium | – | The four setup steps have no criteria | accepted: `company/ui.md` → Group start |
