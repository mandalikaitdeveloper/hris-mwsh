# Security Review: data table, backend

Date: 2027-01-02 · Gate: `backend-security-review` · Author: `claude:claude-opus-5-6` (builder)
Scope: `609729a..442c6a3`, `apps/api`
Status: PASS, no finding

Operations reviewed: 9: the three lists (`POST /hr/accounts/search`, `POST /hr/group/accounts/search`, `GET /hr/group/companies`) and the six reports
(`POST …/export` and `POST …/print` of each list). The other operations of the modules `auth` and `company` did not change.

### Coverage (owasp.md)

- Idempotency: n/a: no record changes. A report repeats only its audit entry.
- Race conditions: not found: count and rows come from one snapshot of `db.ListRead`.
- N+1: not found: the roles of a page or a report come from one query.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API6, API8, API9
- API7, API10: n/a: no outbound call

### Checked, no issue

- **Access (S01, S20).** Each report calls `Require` with its export key first. The read key alone gives 403. Tests cover 401, the other audience, and 403.
- **Company (S09).** A Company report takes the Company from the actor. An unknown id and the id of a person of another Company give the same 404 with one
  text. The Group reports have their own keys (ADR 0028).
- **SQL (D04, D05).** Each value is an argument. The sort column comes from a list. `LIMIT` and `OFFSET` are integers inside the bounds of the input.
- **Cost (S15, S22).** 5 000 rows at most, counted before the first row is read. 10 reports per minute per Account, 60 per client address, and 2 at once.
  `page` ends at 1 000, and each read at 5 s.
- **File (S18).** Each formula sign is escaped. The file is complete before its first byte leaves.
- **Personal data (S02, S03, S28).** A report holds no email. Its audit entry holds the columns, the names of the filters, and the count, and no value. When
  the entry fails, no report leaves.
- `govulncheck`: no vulnerability. `go.mod` did not change.

### Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| The three lists | ok (D05) | n/a | ok (S01, S20) | ok (S09) | ok (`page`, `limit`) | n/a | n/a |
| The six reports | ok: columns from a list | ok: limits (S15) | ok: own key | ok: 404 | ok: cap 5 000 | n/a | ok (S18) |
