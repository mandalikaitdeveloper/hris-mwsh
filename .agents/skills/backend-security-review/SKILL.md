---
name: backend-security-review
description: 'Backend security gate after the tests and before the code review: access, audience, Company isolation, IDOR, SQL, validation, fraud and integrity (balance, idempotency, races), personal data, limits, secrets. Use when an operation is done or for "cek keamanan", "fraud", "race condition".'
---

# Backend Security Review (Gate)

**Fixed gate:** run it, record the findings, give each a disposition, and fix the accepted ones test-first. It does not wait for
the user.
Position, severity, and records: `../backend-code-review/references/gate-protocol.md`.

Rules: S01–S31 (`../backend-dev-flow/references/rules/security.md`), D04, D05, D08–D14, D16, D18, D19, E04, H02–H06, H09, J02–J04,
T07–T11.
`../backend-dev-flow/references/rules/owasp.md` maps the OWASP items to them.

## Scope

Review the changed files and **every** operation of every touched module. A missing check on an unchanged sibling is still a
finding. List
the operations first:

```bash
grep -n 'huma.Register\|OperationID\|x-permission\|x-reference' apps/api/internal/modules/<feature>/routes.go
```

## Checklist

### 1. Access (S01, S05, S20, S27, H08)

- [ ] Each business rule of the module docs has a test. A rule without a test is not implemented. List the gaps first.
- [ ] Each `/hr/*` operation declares a key, and its handler calls `Require` with the same constant first.
- [ ] The key fits the task: read, write, or its own key for a sensitive step. Sub-routes included.
- [ ] A Group operation has a Group key, checks each named Company, and shows no operational data.
- [ ] Each `/me/*` operation takes the person from `act.Self()`. Its input has no employee id and no Company. A colleague's record
      is 404.
- [ ] An `employee` session is 401 on `/hr/*`, and an `hr` session is 401 on `/me/*`. A test per operation.
- [ ] Each public operation has a comment with the reason, a rate limit, and no hint about existing Accounts.
- [ ] Tests: 401, 401 of the other audience, 403 with an actor that lacks only this key.

### 2. SQL (D04, D05, D09)

- [ ] Every value is an argument. Added text is a constant. Sort columns come from the whitelist.
- [ ] `LIKE` input goes through `EscapeLike`.
- [ ] No query in a loop. Each list has its statement-count test. N+1 on a list is 🔴: it is also a way to overload the database.

### 3. Input (H02, H03, S06)

- [ ] Each field has a length, range, pattern, or enum. Each list has `maxItems`.
- [ ] Nothing opens the strict body: no `additionalProperties:"true"`, no `SkipValidateBody`, no `json.RawMessage` or
      `map[string]any` input.
- [ ] A multipart operation has `MaxBodyBytes` and checks the kind by the bytes (`file-upload`).

### 4. Data in answers and logs (H04, E04, S03, S28)

- [ ] Answers are DTOs. `/me` has its own. No hash, token, storage key, or field that the caller should not see.
- [ ] Specific personal data (health, salary, bank account, identity number, biometrics) has its own operation and key, and is in
      no list, export, or options
      answer of another key (S29). ADR 0016 and 0017 are decided before the first such column.
- [ ] No error text of the database, the driver, or a provider reaches the client.
- [ ] A failed sign-in and a refused access leave a log line with ids and an outcome code, without the typed name (S30).
- [ ] Logs, audit entries, and job arguments hold ids, codes, and field names only.

### 5. Configuration and dependencies (S04, S07, S08, S24)

- [ ] No secret in code, tests, or fixtures. New variables are in `.env.example`.
- [ ] No CORS header, no docs, debug, or profiling route.
- [ ] `govulncheck` passes when dependencies changed.

### 6. Jobs and integrations (J02–J05, C04, S21, S23)

- [ ] The job is inserted in the transaction of the change. The worker is safe to repeat.
- [ ] The worker reads the record again, uses `db.InCompany`, and checks the rights of the person who started a long run.
- [ ] Outbound calls have a timeout, a size limit, and a fixed host. They run outside a transaction.

### 7. Company isolation (S09, D13, D16, T10)

- [ ] Each table with Company data: `company_id NOT NULL`, composite foreign keys, unique rules that start with `company_id`, a
      forced policy, and
      narrow grants.
- [ ] Each query filters by `company_id`. The Company comes from the actor, or from the job arguments in a worker.
- [ ] No error, count, or hint tells about another Company, also not in an import or a duplicate check.
- [ ] No grant on a partition, no view without `security_invoker`, and each `SECURITY DEFINER` function has a review (D16, D21).
- [ ] The isolation test covers read, change, delete, actions, and list, with both pools.

### 8. Fraud and integrity (S10–S19, D08, D12–D14)

Apply each check that fits.

- [ ] The input has choices, amounts, and text only. The server computes status, totals, balance, owner, and times.
- [ ] Client time, place, photo, and device are stored and shown as claims. The server time decides (ADR 0005).
- [ ] A POST that moves a balance, posts a document, or sends something takes `Idempotency-Key`, or has an approved exception row with
      its tests.
- [ ] The whole effect is inside `idempotency.Run`, in the same transaction.
- [ ] Amounts have limits in the DTO and a `CHECK`. No float. No overflow.
- [ ] A status change is one conditional `UPDATE` or a locked check. A balance changes in one statement. Edits send `version`.
- [ ] The business day comes from the server time and the zone of the place. A phone cannot choose the day by its clock or its
      zone (D18).
- [ ] A correction of the past needs its own key and a reason, and never changes a posted result (D19, S13).
- [ ] A bulk action has the key of the single action and checks each row again (H09).
- [ ] After slow work before a lock (a hash, an outbound call), the code checks the state again under the lock.
- [ ] Posted rows have no `UPDATE` or `DELETE` grant. A correction is a reversal. A closed period refuses entries.
- [ ] A sensitive step has its own key and a reason. Nobody approves the own request, changes the own record in `/hr/*` against
      the design,
      or grants a right that it does not hold.
- [ ] The race, repeat, and reversal tests exist, and each one failed once when its guard was removed.
- [ ] Exports: own key, cap, audit entry, escaped cells (S18). Uploads: size, kind, pixels, random key, private storage (S19).
- [ ] Sign-in, reset, export, options, and message operations have rate limits per Account and client address (S15).

### 9. Sessions and cost (S22, S25, S26)

- [ ] Passwords use Argon2id behind a limit of parallel hashes. Tokens are stored as hashes. A credential change ends the other
      sessions.
- [ ] No query escapes the time limits, and nothing loops around a failed call (C08, C09). A list uses `db.ListRead`. A search has
      a minimum length.
- [ ] A poll, a timed refetch, and a stream do not extend the session (S31).
- [ ] A stream has its limits (C06). User values are `slog` attributes, never part of the message.

## Coverage report (always)

Check every row of `../backend-dev-flow/references/rules/owasp.md`, also when the change looks unrelated. Fill its report block by
exception.

## Abuse-case walk

For each changing operation, answer each question with the evidence.

1. The client sends another status, amount, owner, or Company. Is it refused? (S09, S10)
2. The same request arrives twice, or 10 times at once. Is there one effect? (S11, D12, T07, T08)
3. An actor without the key, or with a session of the other app, calls it. 403 or 401? Can somebody approve the own request? (S01,
   S14, S20)
4. The id belongs to another Company, or in `/me/*` to a colleague. 404? (S05, S09, T10)
5. The amount is 0, negative, or huge. 422? (S12, D13)
6. The target is posted, or its period is closed. Refused? (S13)
7. The text is a CSV formula, or the file is not what it says. Escaped or refused? (S18, S19)

Each "no" is a 🔴 finding. Add a new abuse case to the table of the module README, so that T11 makes it a test.

## Report format

```markdown
## Security Review: <module or change>
Operations reviewed: N (list)
### 🔴 Must fix
1. **<file>:<line> — <issue> (S01)** Risk: <what somebody can do>. Fix: <specific change>.
### 🟡 Should fix
### Coverage (owasp.md)
<the report block, by exception>
### ✅ Checked, no issue
### Abuse-case walk
| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| POST /… | ok (S10) | 🔴 no key (S11) | ok | ok | n/a | n/a | n/a |
```

With no findings, say so in one line and list what was checked. Write the record in `docs/reviews/` (`feature-execute`). Then
continue with
the fixes and the code review gate. Under the `orchestrator`, a worker ends with `Outcome: checkpoint`.
