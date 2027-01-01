# Security Review: be-company, T3 and T10

Date: 2026-12-31 · Gate: `backend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope of T3: `7e0058b..29c2f54`: `apps/api/internal/modules/company/` and `apps/api/internal/platform/pagination/`. `GET /hr/group/setup` (T8) is not in it
Scope of T10: `ca7a9ed..05a15d9`, the logo. It has its own part at the end
Status: no open finding. C1 and C2 of T3 and L1 to L4 of T10 are accepted and fixed. The fixes of L1 to L4 wait for the code review of T10

Operations reviewed, 11: `get-group-profile`, `rename-group`, `list-companies`, `list-company-options`, `add-company`, `get-company`, `change-company`,
`deactivate-company`, `activate-company`, `get-own-company`, `change-own-company`.

## Findings

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| C1 | low | `service_companies.go`, `Change` | S02, D12 | A PATCH without a real change still raises the version and writes `company.changed` with an empty field list. A person with the write right can fill the append-only log with empty entries, and another open form becomes stale without a reason | After the lock, check status and version, and return the present record when `changedFields` is empty. Test: the version and the log stay | accepted, fixed in `8c3f5b5`. Test: `TestAChangeWithoutANewValueKeepsTheVersionAndWritesNoEntry`; it failed before the fix |
| C2 | low | `dto.go`, `CompanyChangeInput`, `CompanyProfileInput` | H02 | Huma reads `null` for an optional field as a missing one. A client that sends `"address": null` to remove the address gets 200, and the address stays. The contract type allows only a text, so the typed web client cannot send it | Name it in the OpenAPI description of the three fields: "null leaves it as it is". A refusal would need a raw body, which H03 forbids | accepted, fixed in `8c3f5b5`: both change DTOs say it for the address, the phone, and the email |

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

## T10: the logo

Operations reviewed, 6: `start-company-logo-upload`, `complete-company-logo-upload`, `remove-company-logo`, and the same three with `own-company`. Also the new
`logo_url` of the list, the detail, and the profile, and `Service.LogoURLs`.

### Findings of T10

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| L4 | medium | `logo_image.go`, `rewrite` | C01, S22 | The pixel limit does not bound the decode time. A progressive JPEG can hold very many almost empty scans, and the decoder walks the whole image for each one. Measured at 4000 x 4000 pixels in gray: 500 scans (21 KB) took 7 s, 2000 scans (84 KB) took 37 s. About 50 000 scans fit into 2 MB, so one file can take about 15 minutes (an estimate from these times, on a busy machine). The decode ignores the end of the request and keeps its slot. Two such files from one person with the write right stop each logo of every Company and use two processor cores | Before the decode, walk the JPEG markers and refuse a file with more than about 30 scans with the 422 of an unreadable image. Give the decoder a reader that returns the error of `ctx`, so an ended request frees its slot. Test both with a made-up file. L1 lowers the repeats. Reported by the automated review of the commit, then measured | accepted, fixed in `c947c05`: more than 30 scans are 422 at `file`, and the end of the request stops the decode and the encode. Tests: `TestAJPEGWithMoreThan30ScansIsRefused`, `TestAnEndedRequestStopsTheRewriteAtEachStep`; both failed before the fix |
| L1 | low | `service_logo.go`, `CompleteLogo` | S22, C01 | Only the start has a rate limit. A person with the write right can repeat a completion that fails, for the 5 minutes of the upload. Each call reads up to 2 MB and can decode up to 16 million pixels. Two such calls at once hold both slots, so the logos of other Companies wait until 504 | Count the completion with its own limit, for example the numbers of the start. It adds 429 to the contract of the completion | accepted, fixed in `c947c05`: 20 per minute per Account and 60 per client address, with a counter of its own. Tests: `TestTheCompletionHasALimitPerAccount`, `TestTheCompletionHasALimitPerClientAddress`, `TestTheCompletionIsClosedWithoutTheLimiter` |
| L2 | low | `logo_image.go`, `rewrite` | S19, S22 | The 2 MB limit covers the sent file only, not the rewritten one. A noisy JPEG of 4000 x 4000 pixels grew from 424 KB to 845 KB in a measurement, about two times. The worst case of a made-up PNG is not measured. A list of Companies loads each logo at its full size | Refuse a result above a limit with the 422 of too many pixels, or make the image smaller. The number is a decision | accepted, fixed in `c947c05`: a result above 2 MB is 422 at `file`, and the encoder stops at the limit. Test: `TestALogoThatGrowsAbove2MBIsRefused`; it failed before the fix |
| L3 | low | `errors.go`, `toLogoError`; `filestore/s3.go`, `fail` | E04, OWASP-A09 | `filestore.ErrUnavailable` is an error body, so Huma sends it and nobody logs its cause. The request log shows route and 503 only. An operator cannot tell a wrong key from a storage that is down | Log the cause once where the 503 is made. `platform/filestore` is the better place, because each later upload needs it | accepted, fixed in `a7cc8be`: `filestore` logs one line with the action, the status, and the error code or the root cause. The module does not repeat it (`c947c05`). Tests: `TestAnUnavailableStorageLogsItsCauseOnceAndNoKey`, `TestTheLogOfTheStorageNamesTheRequest`; both failed before the fix |

No high finding.

### Measurement for L4 after the fix

Each file fits into 2 MB. One run of the standard decoder and encoder on the shared machine, load about 6. The largest sum is 2.6 s.

| File | Bytes | Decode | Encode |
|---|---|---|---|
| PNG, 174 000 empty text chunks | 2 097 021 | 91 ms | 0 ms |
| PNG, 174 000 empty IDAT chunks, before or after the data | 2 097 021 | 5 ms, 91 ms | 0 ms |
| PNG of 4 x 4 pixels, its data unpacks to 1.9 GB | 1 930 611 | 0 ms, refused | – |
| PNG, empty deflate blocks, each with new code tables | 2 097 014 | 249 ms, refused | – |
| PNG, 4000 x 4000, 16 bit; the same interlaced | 124 128; 124 131 | 249 ms; 324 ms | 908 ms; 1017 ms |
| PNG, 1 x 16 000 000, 16 bit; 16 000 000 x 1 | 139 628; 124 124 | 514 ms; 264 ms | 2079 ms; 975 ms |
| JPEG, 4000 x 4000, 30 almost empty scans, gray; colour | 1368; 1374 | 955 ms; 1103 ms | 119 ms; 242 ms |

- PNG needs no limit of its own. The decoder reads the pixel data once and stops at the size of the image, and the pixel limit bounds that size. Small chunks cost time
  in proportion to the file. `TestAPNGThatUnpacksToMoreThanItsPixelsIsRefused` checks the refusal, not the time.
- Not measured: a JPEG with 30 scans that also fills 2 MB with coefficients. The size of the file bounds this extra work.
- The scan count is never too low. Up to the first scan it walks the segments, because a preview in the metadata can hold the bytes of a scan marker. After it, each such
  pair of bytes counts.
- Left: `ctx` is asked at each read of 64 bytes and at each write. Work between two of them goes on, so a slot can stay busy for a short time after the request ended.

### Coverage of T10 (owasp.md)

- Idempotency: not found: the README has an approved row for the start. The completion has one effect: ten parallel calls show the logo once.
- Race conditions: not found: the completion and the removal lock the row of the Company and check its status again. Ten logos at once leave the shown object and nine
  delete jobs. Ten removals write one entry.
- N+1: not found: the signature needs no query and no network call. The list still runs the same statements for 1 and 20 rows.
- Checked, not found: OWASP-A01, A02, A04 to A08, A10, API1 to API3, API5, API6, API8 to API10
- OWASP-A03: n/a: no dependency changed
- OWASP-A09: found: L3, fixed
- API4: found: L1, L2, L4, all fixed
- API7: n/a: the API opens no address from a request. The host of the storage comes from the environment

### Checked in T10, no issue

- Access: each operation declares its write key, and its handler checks the same constant first. The access test has a row for each of the six.
- Isolation: the Company mode has no Company in its input. An upload of another Company or of another Account is 404, also through the path of the Group mode.
- File: the first bytes choose the format. SVG, HTML, GIF, text, and a broken image are 422. The pixels are checked before the full decode.
- Rewrite: the EXIF block of a JPEG, a text chunk of a PNG, and bytes behind the image are gone. A PNG keeps its clear background.
- Size: the announced size is the limit of the read, so a storage that does not check the signature is no way around it.
- Reused address: the completion never reads the temporary key again, and the final key is written once.
- Failure: a rollback deletes the new object. `ErrUploadCompleted` and an error of the commit itself never do, because the logo can show it. The clean-up covers the rest.
- D03: no storage call runs inside a transaction. The delete jobs and the audit entries are inside it.
- Memory: two rewrites at once per process. An estimate, not measured: a PNG with 16 bits needs 128 MB, and a progressive JPEG without subsampling about 240 MB.
  So plan about 500 MB for this work in the size of the server.
- Answers and logs: no answer has a field for a key. The signed address holds the final key, as ADR 0024 decides. No log line and no audit entry holds an address.
- Not in this review: the rule for the storage provider (`If-None-Match`, signed size) needs the probe against IDCloudHost before the first deploy.

### Abuse-case walk of T10

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| `POST …/logo/uploads` | ok, no key in the input | ok (approved row, 20 per minute) | ok | ok, 404 | ok (0, -1, above 2 MB) | n/a | ok (two types) |
| `POST …/logo/uploads/{upload_id}/complete` | ok | ok (409); a failing one has the limit of L1 | ok | ok, 404 | ok (413) | n/a | ok (422), also for many scans (L4) and a large result (L2) |
| `DELETE …/logo` | ok | ok, no second entry | ok | ok, 404 | n/a | n/a | n/a |

### Guards of T10 that failed once when removed

18 changes of the code through a build overlay, each one red: the announced size, the pixels and their exact limit, the slot and the number of slots, the rewrite, the
three decisions about the new object, the lock of the row, the old key, the status, both limits of the start, the limit of the options per address, the size at the
start, a storage without signatures, and the Company of the upload.

Of the fixes of L1 to L4, two guards had no red run before the code. Both turned red through a build overlay: the walk over the metadata of a JPEG, and the limit of the
completion per client address.
