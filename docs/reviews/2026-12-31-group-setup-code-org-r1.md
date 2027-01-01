# CODE review, track be-org (T4 to T6), round 1: Group setup

Reviewed commit: `214720fde60548f9e4e8fe99e637e9c8df268895`, after the merge of `e6ff676` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, six slices · Author: Claude Code (`claude:opus`)

| Slice | Verdict |
|---|---|
| 1: give and take, rights of a Jabatan | APPROVED |
| 2: Divisions, Jabatan, SQL | APPROVED |
| 3: Group roles, Positions | REVISE |
| 4: copy, options | REVISE |
| 5: routes, DTO, errors | APPROVED |
| 6: tests | REVISE |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| 3-F1, 4-F1, 6-F1 | high, medium, medium | D14, S14, L001 | The rights of the actor are read after the locks of the target, but the rows of the actor are not locked. Another admin can take a right from the actor between that read and the commit | rejected with the reasoning below |
| 5-F1 | low | H05 | `api.md` does not list 422 for a malformed id and 504 for a slow read | accepted: one general line in `organization/api.md` |

**Why the race gives nobody a right.** The change of the actor reads the rights of the actor and writes the target. The revocation writes the rights of the actor and
does not read what the first change writes. So the result of both equals one serial order: the change first, then the revocation. The actor held the right at that
moment. The same window exists in each check of a right in this API, also between the read of the session and the commit.

The dangerous case is another one: the actor gets the very role that the actor changes. There both sides lock the row of that role, `FOR UPDATE` in the change and
`FOR SHARE` in the give. The change reads the own role again after its lock and refuses (`service_company_rights.go`, `service_give.go`). L001 asks for exactly this:
read again the state that the lock protects.

Accepted risk, low: two admins who take the Jabatan of each other at the same moment both succeed. Nobody gains a right, and a Group admin or the system role repairs it. A lock of
the actor in each change would add a deadlock between any two admins for this case only.
