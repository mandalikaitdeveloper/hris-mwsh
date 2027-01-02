# Backend Security Review: CSV import, track `contract` (T2, T3, T4, T10)

- Reviewed range: `110f6d9...4ef7b5e`, `apps/api` only, without `platform/csvfile` and `platform/report` (closed gate: `2027-01-02-location-import-t1-security.md`).
- Reviewer: a fresh session (claude-sonnet-5-6) that wrote none of this code. The CODE review by another model family is a separate gate.
- **Status: CLOSED.** F1, F2, N2, and N5 fixed; N1, N3, and N4 accepted by the orchestrator (column "Disposition").

Operations reviewed: 12. Company (`/hr/locations/imports`, key `location:import`) and Group (`/hr/group/locations/imports`, key `location_setup:import`): template, columns, upload, get, start, rows. Also the worker `location.import` and the jobs `imports.end_stale` and `imports.cleanup`.

## Findings

Paths are under `apps/api/`.

| ID | Severity | Rule | Path:line | Scenario | Fix | Disposition |
|---|---|---|---|---|---|---|
| F1 | must fix | S06, S15, S19, S28; BR28; ADR 0030 | `internal/platform/httpserver/middleware.go:140`, cause `internal/platform/actor/routes.go:115` | The temporary file of an upload stays on the disk of the API. `huma.WithContext` copies the request, Huma parses the form on that copy, and `removeUploads` reads the original, whose `MultipartForm` is nil. Each form part above 8 KB that parses stays: after a 201, a 422, and also a 429. Proof: 14 uploads gave 10 answers 201, 4 answers 429, and 14 files `multipart-*` with the CSV as sent. So the upload is kept without an end, and a key holder fills the disk with about 1 MB per request, above the rate limit too. The test `TestTheTemporaryFilesOfAnUploadGoAwayWithTheRequest` passes because it has no `huma.WithContext` | Keep the parts in memory: set `humago.MultipartMaxMemory` above the largest multipart `MaxBodyBytes` of the API (2 MB now). A probe with this value left 0 files. Or remove the files in a Huma middleware after `next`, on the request of `humago.Unwrap`. Add a test through `app.New` with a signed-in upload | fixed, `eabe8b7` |
| F2 | should fix | S15, S26 | `internal/modules/location/service_import_upload.go:51`, `:88` | Nothing limits the previews of a person or a Company. Each upload stores a new run, and a preview goes away only by the nightly clean-up. The largest file measured stored 3.2 MB of rows. At 10 uploads per minute, one Account can store about 46 GB of rows (before compression) in one day, and they live up to 48 hours | Limit the previews: for example, delete the older previews of the same uploader and Company at an upload, or refuse above a small number. Keep the rate limit | fixed, `a61e463` |
| N1 | note | S15, S22 | `internal/modules/location/service_import_upload.go:28`, `:37` | No limit of parallel checks (`import-pipeline` proposes 2, then 429). Ten parallel uploads of the largest file: 704 MB allocated, peak heap 278 MB, 165 ms. One worst upload allocates about 600 MB in 180 ms. The limit counts only a form that Huma accepted. The download and the status have no limit; a Group call uses one transaction per Company, at most 100 | Add the cap of 2 checks per process if the API gets little memory | accepted by the orchestrator |
| N2 | note | BR28, privacy §3.6 | `internal/platform/imports/imports.go:51`, `internal/app/jobs.go:59` | The clean-up runs once a night. So a preview and the rejected rows of a batch live up to 48 hours, not 1 day, and the rows of `rows_changed` up to 8 days, not 7. Without a worker, nothing goes away | Run the clean-up each hour, or write "up to one more day" in BR28 | fixed, `72367c9` |
| N3 | note | S09 | `internal/modules/location/service_import_status.go:83` | A Group key reads the batch and the rows of a Company that closed after the upload (200 and 200), while the Location operations of that Company answer 404. A start is 409, and an upload rejects the code. The rows come from the file; a reason can say that a stored Location is inactive or has the name | Decide in the module docs, or leave out the closed Companies in the read | accepted by the orchestrator |
| N4 | note | S26 | `internal/platform/apierror/text.go:17` | A direction mark such as U+202E passes in a name and an address, because the check refuses control characters (`Cc`) only. The form accepts the same, so the import adds no new rule | Decide for the whole platform, not for the import | accepted by the orchestrator |
| N5 | note | D03 | `internal/modules/location/service_import_upload.go:88`, `service_import_status.go:118` | `db` repeats a transaction after a deadlock. These two functions add to variables outside it, so a repeat counts twice. A deadlock is very unlikely here. The numbers would be wrong, but a file without a wrong row stays at 0 | Set the values inside the function and add them after the commit | fixed, `269a6a7` |

## Checked, without a finding

Proof "probe" means a temporary test of this review, removed afterwards. Proof "test" means a test of the range. The tests of `platform/imports`, `platform/httpserver`, `migrations`, and `modules/location` passed with `-race` at `4ef7b5e`.

| Subject | Result | Proof |
|---|---|---|
| Access, 12 operations | No session 401. Employee session 401. All other Location keys and the key of the other mode: 403 | probe, each operation in both modes |
| Foreign id | Other Company 404 (Company mode). Other mode 404. Other module 404. Closed Company in the Company mode 404 | probe: get, start, rows |
| Right between upload and start | The route group reads the keys on each request, so a start without the key is 403 | code `actor/routes.go` |
| Right at the job | Lost key, closed Account, closed Company: the run fails with `right_lost` and writes nothing. The right of the starter counts, not the one of the uploader | test `TestAStarterWithoutTheRightWritesNothing`, `TestTheRightOfTheStarterCountsNotTheOneOfTheUploader` |
| `started_by` | Set only by the start, in one conditional update from `previewed`, from the session. A check ties it to the status. The policy stops another Company. The role can update the column, which the start needs; no other statement writes it | migration, `platform/imports/repository.go`, test `TestAnImportRunIsVisibleAndWritableOnlyInItsCompany` |
| Row security | `import_runs` has a forced policy, and each query of a run filters `company_id`. The two schedules list the Companies and work in `db.InCompany`, one at a time | code, migration, tests of `platform/imports` |
| Batch table without a policy | Only the Group operations read it. The Company mode asks for `batch_id IS NULL`, so a person of one Company reads no batch and no run of a batch. The table holds ids, counts, and the rows without a known Company | code, probe (other mode 404) |
| SQL | Each value is an argument. The added texts are constants | code of `repository.go` in both packages, `queries.sql` |
| File limits | Above the frame 413. Two files 422. 900 files in one form 422. A header or a record over many lines, 30 000 cells in one row, a cell of 900 KB: answered in at most 40 ms. A file of 500 rows with 500 postal codes: 180 ms. Group file with 99 Companies and 500 rows: 643 ms | probe |
| Sender | A cancel in the middle leaves no file. A slow sender is cut after 20 s. A Content-Length below or above the body: 422. A length of 30 MB: 422, connection closed | probe over a socket |
| NUL, invalid UTF-8, zip, image | Refused or read as Windows-1252 | closed gate of T1 |
| A cell as data | Bound values only. Control characters make a wrong row. The download escapes each cell, and a downloaded file goes back in. Reason texts hold no HTML, only names of the region data | code `dto_import_rules.go`, `service_import_download.go`, closed gate of T1 |
| Start | Two or ten at once give one job. A start against the clean-up leaves no half result. One batch by two people starts each run once. A change of the choice checks the wrong rows again. `import_has_errors` comes first | tests `TestTenParallelStartsInsertOneJob`, `TestAStartAgainstTheCleanUpNeverLeavesAHalfResult`, `TestTwoBatchesThatShareACompanyStartedAtOnceGiveItOneImport`; code `platform/imports/runs.go` |
| Worker | The job twice writes once. A late worker after the end writes nothing. A change by the form during the write cannot slip in. An add at 499 Locations keeps the limit of 500 | tests of `import_job_test.go`, `import_job_race_test.go` |
| Lock order | Worker: run, count lock, Locations of the file by id. Add: count lock, then insert. Change, status, delete: one Location. No path holds one of these and then waits for an earlier one, so no cycle | code |
| Personal data and values | Audit entries hold counts, codes, and the choice. Job arguments hold two ids. An error that River stores keeps the database code and the constraint name only. Log lines hold the route pattern and ids. A refused file names a header of the template or a line number | code, test `TestAnImportWritesTheRowsOfTheFile`, log lines of the probes |
| Life of the rows | A run that ends loses its rows and ignored columns, except `rows_changed` (7 days). A batch with rejected rows can never start, so it goes away with its previews | code `maintenance.go`, test `TestTheCleanUpFollowsTheAges` (period: see N2) |
| Dependencies and secrets | No change of `go.mod`. No secret in the range | diff |

## Coverage (owasp.md)

- Idempotency: not found. The upload writes no Location; the start is one conditional update (exception row of S11 in the module README).
- Race conditions: not found. Tests with ten parallel starts, the job twice, the form, and the add.
- N+1: not found. Statement count tests of the upload and the worker. The Group mode has one transaction per Company, at most 100 (ADR 0030).
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except the items below.
- API4: found, F1, F2, N1.
- API7, API10, OWASP-A07: n/a, no outbound call and no sign-in in the range.

## Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| upload | ok: Company from the session, Group codes checked | F2: each repeat stores a preview | ok | ok | ok: 1 MB, 500 rows | n/a | F1: the temporary file stays |
| start | ok: `existing` only | ok | ok | ok | n/a | ok: 409 | n/a |
| get, rows | n/a | n/a | ok | ok, N3 | n/a | n/a | ok: escaped |
| template, columns | n/a | n/a | ok | n/a | n/a | n/a | ok |
| worker | ok: checks again | ok | ok: right of the starter | ok | ok: limit 500 | ok | n/a |

## Limits

- The probes ran on one developer machine against `hris_core_test_*` and Redis index 7. Times and memory are not those of a server.
- No test with a proxy or with `hr-web` in front of the API.
- The deadlock analysis and N5 come from the code, without a test.
- An import writes no audit entry per Location, only for the run with counts. The module README accepts this (S02 row).
- The download of the rows writes no audit entry. It gives back the uploaded file to each holder of the key.
- Proposed abuse case for the module README (not changed here): "AB13: a key holder sends many uploads to fill the disk or the database. Expected: no file stays, and the previews are limited."
