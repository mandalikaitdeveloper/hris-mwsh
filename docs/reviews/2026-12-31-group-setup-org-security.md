# Security Review: organization, track be-org (T4, T5, T6)

Date: 2026-12-31 · Gate: `backend-security-review` · Author: `claude:opus-5.6`, the session that built the code
Scope: `7e0058b..a14957a`, the module `organization` in `apps/api/internal/modules/`
Status: dispositions of the coordinator, 2026-12-31: S1 accepted, fixed in T22. S2 decided: BR18 now says that the delete of a Jabatan without a holder needs no reason. This launch fixes no finding, as its task says

Operations reviewed: 32. 9 for one Company in the Company mode, 9 for one Company in the Group mode, 2 for the copy, 5 for the Positions, and 7 for the
Group roles. Also the four methods that the module `auth` will call: `GiveCompanyRole`, `TakeCompanyRole`, `GiveGroupRole`, and `TakeGroupRole`.

## Findings

No high and no medium finding.

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix |
|---|---|---|---|---|---|
| S1 | low | every text field of the module, for example `NewDivision.Name`; the cause is in `apps/api/internal/platform/apierror/apierror.go` | OWASP-A10, E02 | A name with a zero byte passes the validation. PostgreSQL refuses it, and the answer is 500 instead of 422. Nothing is written or leaked, but each such request makes an error line in the log. Seen with `POST /hr/organization/divisions`. **[Likely]** the text fields of the other modules do the same | In `apierror.From`, map the PostgreSQL code `22021` to 422 `validation_failed`, with a test. This track may not write `platform/`, so the coordinator names the owner |
| S2 | low | `service_structure.go`, `DeleteCompanyRole` | S14, BR18 | In the Group mode, the delete of a Jabatan with rights asks for no reason. BR18 asks for one on "every such change", but `api.md` and the dialog in `ui.md` have none. Nobody holds the Jabatan, and the audit entry keeps the actor and the removed keys. So only the "why" is missing | The owner decides. Either write the exception into BR18, or give the operation a `reason`, which is a contract change |

## Preconditions that the review of T7 must check first (N4)

The give and take methods cannot see these conditions. If `auth` breaks one, the method is not safe:

1. `LockSystemRole` runs first, and then the row of the Account is locked. Without the Account lock, two gives at once can replace a Jabatan whose
   rights were never compared.
2. `auth` itself applies "Rights of a target": in the Company mode, a person with access beyond this Company is changed by the Group only.
3. For a Jabatan, the transaction shows the rows of that Company. For a Group role, it has no Company.

## Accepted by design, so no finding

- A holder of `organization_setup:grant` gives each Company right to somebody else (BR18, owner).
- The rights page shows the name and the username of the first 20 holders with the read right for the structure (`api.md`).
- The key of the operation comes from the request, as `data.md` D14 allows. The rights that decide what moves are read again after the lock.

### Coverage (owasp.md)

- Idempotency: not found: checked each POST. No operation moves money or sends something. A second add meets a unique constraint, and a second copy
  finds every row. An add of a Division, a Position, or a Group role after a lost answer gets 409 `name_taken`.
- Race conditions: not found: checked the lock order of `flow.md` in each method, and that the state is read after the lock. Tests with 10 parallel
  calls, and tests in which a held lock makes the overlap certain, cover the moves, the versions, the rights, the give and take, the delete, and the copy.
- N+1: not found: the tree, both rights pages, the list of Group roles, and the copy run the same number of statements for 1 and 20 rows.
- Checked, not found: OWASP-A01, OWASP-A02, OWASP-A04 to OWASP-A09, API1 to API6, API8, API9
- OWASP-A03: n/a: no dependency changed
- OWASP-A10: found: S1
- API7, API10: n/a: the module calls no other system

### Checked, with the evidence

| Check | Evidence |
|---|---|
| Each key alone against each operation, both audiences, and a key of the other scope | `TestEachOperationOpensWithItsKeyOnly`; `TestEveryOperationOfTheModuleIsInTheAccessTable` fails for an operation without a row |
| Company isolation with the policies and without them | `TestARowOfAnotherCompanyIsNotFound`, `TestTheQueriesKeepTheCompaniesApartWithoutThePolicies` |
| A Group operation in an inactive or unknown Company | `TestTheGroupModeWorksInAnActiveCompanyOnly`, `TestACopyNeedsTwoActiveCompanies` |
| The own rights, and rights that the actor does not hold | `TestACompanyAdminMovesOnlyOwnRightsAndNeverInTheOwnJabatan`, `TestAGroupAdminMovesOnlyOwnGroupRightsAndNeverInTheOwnRole` |
| The rights of the actor after the lock (L001) | the five tests with "Waited" in their name that concern rights |
| Limit of the options (S15) | `TestTheOptionsAreLimitedPerAccountAndPerAddress`; without Redis the answer is 503 |
| Audit without a personal value (S28) | entries hold ids, field names, keys, counts, and the reason code |

Each guard was removed once, and its test then failed: `/tmp/group-setup/org-T4-red-guards.log`, `org-T5-red-guards.log`, `org-T6-red-guards.log`,
`org-T6b-red-guards.log`, `org-T6c-red-guards.log`. One removed filter changed no answer: the lock query of a Jabatan without its Company. The next
query still answers 404.

Not run here, by the task: `-race` and the whole suite. The coordinator runs both after the merge. No program ran against a development database.

### Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| Divisions and Jabatan: add, change, delete | ok, strict body | ok, version, constraint, lock | ok, 401, 403 | ok, 404 | ok, limits 409 | n/a | n/a |
| rights of a Jabatan and of a Group role | ok, keys against the registry | ok, one of 10 | ok, own role 403 | ok, 404 | n/a | n/a | n/a |
| Positions: add, rename, order, delete | ok | ok, one order of 10 | ok, Group key only | n/a, Group data | ok, limit 409 | n/a | n/a |
| Group roles: add, rename, delete | ok, system role 409 | ok | ok | n/a, Group data | ok, limit 409 | n/a | n/a |
| copy | ok, fingerprint | ok, two at once leave one structure | ok, rights need their own key | ok, 404 | ok, limit 409 | n/a | n/a |
| give and take for `auth` | ok | ok, 10 gives leave one | ok, own Account 403 | ok, not found | n/a | n/a | n/a |
