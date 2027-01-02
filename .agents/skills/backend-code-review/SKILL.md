---
name: backend-code-review
description: 'Review Go backend code (apps/api) against the backend rule IDs; report findings by severity with file:line and a fix. Use for "review backend", a diff, branch, or snippet, and as the backend code review gate. Not for frontend code (use frontend-code-review).'
---

# Backend Code Review (Gate)

Position, reviewer, modes, severity, and report rules: `references/gate-protocol.md`.

## Procedure

1. Read `../backend-dev-flow/references/rules.md` (the index). Open a detail file only for a rule that you need to confirm.
2. Check that the earlier gates ran. A skipped one is 🔴:
   - `backend-security-review` for a change of an operation, SQL, an upload, or a job;
   - tests for each changed service method and operation (T01, T02);
   - tests for races, idempotency, statement count, and isolation where they apply (T07–T10).
3. Check the diff against the table below, then against the rest of the catalog. Also check reuse and names (`AGENTS.md` → Coding
   guidelines):
   code that repeats a package of `internal/platform/` or another module, and names that differ from `docs/product-context.md`.
   Search with
   Grep, or `codegraph query <name>` (`docs/conventions/discovery.md` §1).
4. Run the cheap tool checks. A read-only reviewer reads the output of the author instead.
   ```bash
   (cd apps/api && golangci-lint run ./...)
   bun .agents/skills/backend-verify/scripts/check-backend-rules.ts --candidates   # with the lines that need a human
   ```
   Both scan the whole backend. For a pending change, keep only hits in changed files.
5. Write the report. Cite the rule ID in each finding.

## High-miss checks

| Rule | Check | 🔴 when |
|---|---|---|
| S01, H08 | Each `/hr/*` operation declares a key, and the handler calls `Require` with the same constant first | Missing or different |
| S20 | One audience per operation | One handler or DTO serves `/hr` and `/me`; the audience comes from the request |
| S05 | `/me/*` takes the person from `act.Self()` and the Company from the actor | An employee id or a Company in the input; a record loaded by id without the owner |
| S09, D16 | `company_id` in every query, in `db.InCompany`; policy and composite foreign keys in the migration | A query without the filter, a table without a policy, a Company from the body |
| S02, S28 | `audit.Record` in the transaction, without personal values | Missing, outside, or a value in `Details` |
| D03, J02 | Change, audit, and job in one transaction; no outside call in it | Two transactions, `Insert` after the commit, HTTP inside |
| D12 | One conditional `UPDATE`; `version` for each edit | Status read without a lock, then a plain `UPDATE`; an edit without `version` |
| D08, S12 | Balance changed in SQL with its limit | Read, compute, write; a float; no range in the DTO |
| D13, E03 | Constraint for each rule, mapped by name | Service check only; a violation answers 500 |
| D14 | Check and act under one lock, in id order | Values carried between transactions |
| S10 | The input holds no status, total, owner, or Company | Any of them |
| S11 | `Idempotency-Key` and `idempotency.Run` around the whole effect | Missing without an approved row; an effect outside `effect` |
| S13 | No `UPDATE` or `DELETE` path or grant for posted rows | Present |
| S14 | Own key and reason; nobody approves the own request or changes the own record | Missing |
| S27 | A choice comes from an options endpoint; the save checks the id again | The task needs the read key of another module |
| A02, A04 | Other modules only through the service; no HTTP in a service; no SQL outside the repository | Violated; also SQL text on a foreign table |
| E01, E02 | Errors mapped once; the rest passes to `apierror.From` | Every error becomes one business error; an internal text reaches the client |
| G06 | No ignored error; `rows` closed and checked | `_ =` without a reason; `rows.Next` without `rows.Err` |
| G01 | No index, nil map, or nil pointer that data can reach | Present |
| C07 | `ctx` of the caller everywhere; nothing required after the commit | `context.Background()` in a request path |
| C03 | No goroutine for required work | Present |
| H02, H04 | Limits on each field; DTOs per area with unique names | A field without a limit; a store row or a shared DTO in an answer |
| H06 | `/me/*` changes only by addition after the first native release | A removed, renamed, or narrower field |
| D09, T09 | No query per row, also behind a helper | Present, or no count test for a list |
| D10, D05 | `ReadNumbered` or keyset, limit 100, page 1 000, sort whitelist | `OFFSET` by hand, no limit, sort from input |
| D11 | Soft delete has partial indexes, archive, job | A part is missing |
| D15, D17 | The running release works after the migration (from the first release on); lock limit; `CONCURRENTLY` alone | Rename or drop in one step; old rows filled inside the migration |
| D18, T14 | A day comes from `localtime` and a zone from data; edges of the day tested | `CURRENT_DATE`, a zone in the code, "same date" for a night shift |
| D19 | A fact that changes on a date has periods and `WITHOUT OVERLAPS` | A planned change overwrites the present; a correction changes a posted result |
| D20 | Large lists filter and sort with operators that work under the policy; the plan was read as `hris_app` | ENUM, array, or range filter on a large table |
| D21 | A growing table names rows per year, retention, and the partition key | Missing for attendance, audit, or log tables |
| H09 | A bulk action gives a result per row, in one transaction with one statement per step | A loop of single calls; one refused row hides the others |
| S29 | Specific personal data in its own operation with its own key | In a list, a shared DTO, or an export of another key |
| C08, C09 | One layer repeats; the inner time limit ends first | A loop around a call; a client limit below the limit of the server for a write |
| J03, J05 | The worker is safe to repeat; permanent errors cancel | A second run changes something |
| C06, J11 | A stream and a stored run end | No limit, no session check, no schedule |
| S03 | No secret or personal value in a log, an error text, or a path | Present |
| T07, T08, T10 | The race, repeat, and isolation tests exist and can fail | Missing; sequential calls; isolation only with one pool |
| T11 | One test per Abuse cases row | A row without a test |

## Report format

````markdown
# Code Review: <scope> (<mode>, self-review: yes/no)

## 🔴 Critical (must fix)
### 1. <short title> (<rule ID>)
`apps/api/internal/modules/<feature>/service.go:42`
Problem: <what is wrong and the concrete consequence>.
Fix:
```go
<corrected code>
```

## 🟡 Should fix
## 🟢 Nits
## ✅ Good
- <specific, at most 3>

Gates: security review <ran | n/a | MISSING>, tests <present | MISSING>, lint <clean | N>.
Coverage: <the report block of `../backend-dev-flow/references/rules/owasp.md`, by exception>
````

No findings → "No issues found", the rules that you checked, and the gate line.
