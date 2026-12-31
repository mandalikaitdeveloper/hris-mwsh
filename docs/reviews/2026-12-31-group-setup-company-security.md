# Security Review: be-company, T3

Date: 2026-12-31 · Gate: `backend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope: `7e0058b..29c2f54`: `apps/api/internal/modules/company/` and `apps/api/internal/platform/pagination/`. The logo (T10) and `GET /hr/group/setup` (T8) are not in it
Status: OPEN, two low findings wait for a disposition

Operations reviewed, 11: `get-group-profile`, `rename-group`, `list-companies`, `list-company-options`, `add-company`, `get-company`, `change-company`,
`deactivate-company`, `activate-company`, `get-own-company`, `change-own-company`.

## Findings

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| C1 | low | `service_companies.go`, `Change` | S02, D12 | A PATCH without a real change still raises the version and writes `company.changed` with an empty field list. A person with the write right can fill the append-only log with empty entries, and another open form becomes stale without a reason | After the lock, check status and version, and return the present record when `changedFields` is empty. Test: the version and the log stay | open |
| C2 | low | `dto.go`, `CompanyChangeInput`, `CompanyProfileInput` | H02 | Huma reads `null` for an optional field as a missing one. A client that sends `"address": null` to remove the address gets 200, and the address stays. The contract type allows only a text, so the typed web client cannot send it | Name it in the OpenAPI description of the three fields: "null leaves it as it is". A refusal would need a raw body, which H03 forbids | open |

No high and no medium finding.

### Coverage (owasp.md)

- Idempotency: not found: no operation moves a balance, posts a document, or sends anything. The approved row of the README covers adding a Company: the unique code
  refuses a repeat, and ten parallel calls add one.
- Race conditions: not found: the profile, the status, and the name of the Group change in one conditional statement. Ten parallel calls save one in each of the five
  race tests. A change that waits for an uncommitted deactivation is refused.
- N+1: not found: the list runs the same statements for 1 and 20 rows. The options run one query.
- Checked, not found: OWASP-A01, A02, A04 to A10, API1 to API6, API8, API9
- OWASP-A03: n/a: no dependency changed, so `govulncheck` did not run
- API7, API10: n/a: no outbound call

### Checked, no issue

- Access (S01, S20, S27, H08): each operation declares one key or the reference, and its handler checks the same constant first. The test gives the caller every other key
  of the scope and expects 403. No session and an employee session are 401.
- Isolation (S09): the Company mode has no id in its input. Another Company in the header is 404, and it gets no change and no audit entry. `companies` has no policy, as
  `data.md` decides, so a second run with the owner pool would prove nothing more.
- Tampering (S10, H02): `code`, `status`, `logo_key`, and `id` are unknown fields in the Company mode, and `status` in the Group mode.
- SQL (D04, D05): each value is an argument. The search uses `^@`, so `%` is text. The only order is a constant.
- Input: control characters and bytes that are no text are 422, not 500. An email with a display name is refused.
- Status (S14): its own key, a reason from a fixed list, and the version.
- Audit (S02, S28): one entry per change in the same transaction, with the Company that changed, field names, status names, and the reason code. No value of a field.
- Answers (H04): no `logo_key`. The options hold exactly three fields and active Companies only.
- Limits (S15, S22): the options allow 120 calls per minute per Account and 600 per client address, and close without Redis. Lists have a 5 second limit and 100 rows.
- Grants: `hris_app` cannot delete a Company.

### Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| `PUT /hr/group/profile` | ok | ok (version, 0 for the first save) | ok | n/a | n/a | n/a | n/a |
| `POST /hr/group/companies` | ok | ok (unique code) | ok | n/a | n/a | n/a | n/a |
| `PATCH /hr/group/companies/{company_id}` | ok | ok (version, AB4) | ok | ok, unknown is 404 | n/a | n/a | n/a |
| `POST …/deactivate`, `…/activate` | ok | ok (status and version) | ok | ok, unknown is 404 | n/a | n/a | n/a |
| `PATCH /hr/company` | ok | ok (version) | ok | ok, 404 | n/a | n/a | n/a |

### Guards that failed once when removed

Nine changes of the code through a build overlay: version and status of the profile change, version and old status of the status change, version of the Group name, both limits of the
options, the Company of the audit entry, and the filter of active options. Each one turned its test red.
