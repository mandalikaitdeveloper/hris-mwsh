# CODE review, tracks be-company (T3) and be-files (T9), round 1: Group setup

Reviewed commits: `29c2f544da1ab638df18f3bed625932f8df6af60` and `c1d7c108cc477b17ff2a3eabb7d87b141bb282a3`, the ranges since `7e0058b` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, five slices · Author: Claude Code

| Slice | Verdict |
|---|---|
| 1: service, SQL, and pagination of `company` | REVISE |
| 2: DTO, handlers, routes | REVISE |
| 3: HTTP and race tests | APPROVED |
| 4: file storage, port and uploads | APPROVED |
| 5: file storage, jobs and config | REVISE |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| C-1 | medium | S22, D10 | The session reads every Company, and nothing limits their number | accepted: at most 100 Companies (BR10), checked under a lock |
| C-2-1 | medium | contract docs | `GET /hr/group/companies/options` is missing in `company/api.md` | accepted in part: `organization/api.md` → Options endpoints had it. `company/api.md` has it now too |
| F1 | low | E04 | The test of the error answer checks one value only | accepted |
| FS4-1 | low | T04 | The fake storage accepts an upload after the address expired | accepted risk: the probe on MinIO proves the expiry of the real one (403), and no test of ours waits for it |
| FS-1 | medium | S21 | The endpoint of the storage has no host allowlist | rejected: S21 covers a URL from a user, a setting, or a job payload. This one comes from the environment of the operator only, as the address of the database does |
