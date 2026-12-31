# Security review: track be-files (T9) of the Group setup

Date: 2026-12-31 · Reviewer: the building session (`claude:sonnet`) · Code: `1920602` against `7e0058b`
Gate: `backend-security-review`. All four findings are accepted and fixed: `1e8a4e1` (F1, F2) and `4228fde` (F3, F4).

Operations reviewed: 0. T9 adds no operation, and `company` registers none. T10 reviews the logo operations.

## Must fix

None.

## Should fix

### F1 — `Prepare` signs a transfer without a size limit when the size is 0 or less (S19, S06)

`apps/api/internal/platform/filestore/uploads.go`, `Prepare`. The SDK signs `content-length` only when the size is above 0.
`Save` then fails on `file_uploads_size_bytes_ck`, so a caller that returns the address only after `Save` leaks nothing.
The guard depends on that order.
Fix: `Prepare` returns an error for `Size <= 0`. Add a test.

Disposition: accepted, fixed in `1e8a4e1`. `TestPrepareRefusesASizeOfZeroOrLess`.

### F2 — Two completions at once can overwrite the shown object (D12, S19)

Both calls pass `Find` and both `Put` under the same final key. The browser can change the temporary object between the two
reads. The loser of `Complete` can write after the winner: the shown object then changes without an audit entry.
The actor already holds the write right, and the bytes are still checked and rewritten.
Fix: a `Put` of a final key is conditional (`If-None-Match: *`), and the loser gets `ErrUploadCompleted`. Probe MinIO and the
provider first. T10 must not delete the final object in that branch.

Disposition: accepted, fixed in `1e8a4e1`. `Put` sends `If-None-Match: *` and never overwrites; status 412 becomes
`ErrUploadCompleted`, and the fake does the same. MinIO refuses the second write (probe below). Tests:
`TestAPutIsConditionalAndARefusalMeansCompleted`, `TestTheFakeNeverOverwritesAStoredObject`, the probe.
A provider that ignores the header leaves a small window; the probe before the first deploy covers it.
Rest for T10: a crash between `Put` and `Complete`, or a lost answer of `Put`, leaves a final object. A retry of that
completion then gets `ErrUploadCompleted`, so the person starts a new upload.

### F3 — One failing object stops the clean-up of every later Company (S22, J05)

`apps/api/internal/platform/filestore/cleanup.go`. `Cleanup` returns at the first error, in the order of the Company ids.
An object that always fails keeps the rows of all later Companies. A batch of 100 slow calls can also pass the job timeout
of 2 minutes before it deletes one row (J12).
Fix: continue with the next Company and return the joined errors. Delete the rows in steps of 10.

Disposition: accepted, fixed in `4228fde`. The run also stops when its context ends. Tests:
`TestCleanupGoesOnWithTheNextCompanyAndJoinsTheErrors`, `TestCleanupDeletesTheRowsInStepsOfTen`,
`TestCleanupStopsWhenItsContextEnds`. Rest: an object that always fails still keeps the later rows of its own Company.

### F4 — The delete job trusts the keys of its arguments (J04, S09)

`apps/api/internal/platform/filestore/jobs.go`. The worker deletes each key, also one outside the Company of the arguments.
Only server code writes the arguments today.
Fix: a key without the prefix `<company_id>/` cancels the job (`river.JobCancel`). Add a test.

Disposition: accepted, fixed in `4228fde`. The job checks every key before the first delete.
`TestTheDeleteJobRefusesAKeyOutsideItsCompany`.

## Coverage (owasp.md)

```markdown
- Idempotency: n/a: no operation in this diff. `DeleteLater` and both jobs are safe to repeat.
- Race conditions: found: finding F2. `Complete` itself is tested with 10 parallel calls.
- N+1: not found: the clean-up runs one query per Company, as `company/data.md` requires, and no query per row.
- Checked, not found: OWASP-A02 to A05, A09, API8, API10
- OWASP-A01: found: finding F4
- OWASP-A06: found: finding F1
- OWASP-A07: n/a: no authentication change
- OWASP-A08: found: finding F2
- OWASP-A10: found: finding F3
- API1: n/a: no operation; `Find` and `Complete` filter by Company and Account
- API2: n/a: no authentication change
- API3: n/a: no operation and no DTO
- API4: found: findings F1 and F3
- API5: n/a: no operation
- API6: n/a: no business flow
- API7: not found: the only host comes from the environment
- API9: n/a: no route
```

## Checked, no issue

- S04: the five variables come from the environment. A config error names the variable only. `.env.example` holds no value.
- S03, S28: no signed address and no key of the storage goes into a log line or an audit row of this code. The job
  arguments hold the Company id and object keys. An error of a failed call can name the object path in the log of River.
- D04, D16, S09: each value is an argument. Each query on `file_uploads` filters by `company_id` and runs in `db.InCompany`.
  `TestThePolicyHidesTheUploadFromAnotherCompany` proves the policy.
- D12, T07: `Complete` is one conditional `UPDATE`. Ten calls at once give one success.
- J02, J03: `DeleteLater` uses `InsertTx`. Both jobs are safe to repeat.
- C04, S23: each call of the storage has a deadline of 20 s. `Get` stops at its limit, also without an announced length.
- S19: keys are random and hold no file name. A read address forces `attachment` and lives 30 minutes at most.
- S07: the code sets no CORS header. The CORS rule belongs to the storage.
- S08: `govulncheck` reports no vulnerability.
- The endpoint needs `https`, except on this machine.

## Probe on MinIO (plan note N3)

| Request | Status |
|---|---|
| Signed `PUT`, right body | 200 |
| `PUT` with a larger or a smaller body | 403 `SignatureDoesNotMatch` |
| `PUT` in chunks, without a length | 411 |
| `PUT` with another content type | 403 |
| `PUT` to an expired address | 403 |
| Preflight from `http://localhost:3201` | 204 with the allowed origin |
| Preflight from a foreign origin | 204 without it, so a browser blocks |
| Signed `GET` | 200, `attachment` |
| `GET` without a signature | 403 |
| Second `PUT` of one key from the API, `If-None-Match: *` | 412, the object is unchanged |
| 10 such `PUT` calls of one new key at once | 1 stored, 9 refused |

MinIO enforces the signed size. The same probe against IDCloudHost stays open and blocks the first deploy.

## Left to T10

- Rights, audit of start and completion (S02), the 2 MB limit, the list of content types, the pixel limit, the limit of two
  rewrites at once (C01), and the rate limit of the upload (S15).
- Delete the final object when the completion transaction fails for another reason than a second completion.

## Abuse-case walk

No changing operation exists in this diff.
