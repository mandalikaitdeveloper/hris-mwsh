---
name: import-pipeline
description: 'Import a CSV end to end, API and hr-web: template, upload, preview with row errors, execute in the worker, progress, result, for one Company or as Group setup. Use for any bulk import, its endpoints, wizard, or plan rows: "import karyawan", "template CSV", "import macet".'
---

# Import Pipeline (API and hr-web)

Every bulk import uses one pipeline: **template → preview → execute → result**. The API checks the file inside fixed
limits, and the worker writes the rows. A request never writes them: it would hit the timeout, a retry would write twice, and
the user would see no progress. Rules: S01, S05, S06, S09, S18, S19, D09, D13, J02–J04, J11, S27.

**State on 2027-01-02:** built for the Locations (ADR 0030). `employee-web` has no import. Copy this example:

| Part | Place |
|---|---|
| Runs, batches, states, clean-up | `apps/api/internal/platform/imports/` |
| Read and write a CSV | `apps/api/internal/platform/csvfile/` |
| Columns, check, start, write | `service_import_*.go`, `import_handlers.go`, and `jobs.go` of `apps/api/internal/modules/location/` |
| Wizard | `apps/hr-web/src/features/location/import/` |

An import of at most 500 rows is one transaction per Company. Chunks are not built. Build them only for a larger limit.

| Reference | Read when |
|---|---|
| `references/csv.md` | Template, separator, encoding, lost zeros, formula signs |
| `references/frontend.md` | The wizard, its queries, its states |
| `../backend-jobs/references/long-running.md` | The table, the worker, dead runs, clean-up |

## Company or Group

Decide first (ADR 0008). Ask the user when the PRD does not say it.

| | Company import | Group import |
|---|---|---|
| Use | operational or master data of one Company | setup data, for example the first employees of several Companies |
| Route | `/hr/<feature>/imports` | `/hr/group/<feature>/imports` |
| Key | `<module>:import`, scope Company | its own key, scope Group |
| Company of a row | the active Company. A Company column is refused | a required column with the Company code. The API checks each code against the Companies of the actor |
| Transaction | chunks in `db.InCompany` | the rows sorted by Company, chunks per Company in `db.InCompany`. No chunk mixes two |
| Duplicate check | inside the Company | inside each Company. An equal row in two Companies is no error and is not reported (ADR 0008) |
| Result | counts | counts per Company. One can fail while another is done, and the screen says so |

## Limits

The owner confirmed the values of the Locations (2027-01-02). Ask again for a module with more rows or personal data.

| Limit | Locations |
|---|---|
| File | 1 MB, 500 rows, CSV only |
| Running imports per Company (or in the Group mode) | 1 per module |
| Checks at the same time per API process | no limit; the small file bounds the cost. Set one for a larger file |
| Rows per transaction | all rows of one Company |
| Life of a preview that nobody started | 1 day, or until the same person uploads another file in the same mode |
| Life of the rows after the run | none; 7 days after the failure `rows_changed`. For personal data the owner decides (`docs/conventions/privacy.md`) |

**Where the rows live.** The original file is not kept. The checked rows lie in the `bytea` column `rows` of `import_runs`, under the
policy of the Company (ADR 0009). Never use the local disk: the worker can run on another machine, and a part of an upload can stay there
(`file-upload/references/backend.md`).

## Flow

```
template  → GET  <base>/imports/template      → CSV with the header row, from the column list
upload    → POST <base>/imports               → check EVERY row, store the rows, write no business row → 201 previewed
confirm   → POST <base>/imports/{id}/start    → previewed → pending, and InsertTx of the job, one transaction → 202
worker    → check again, write, count, and end the run in one transaction per Company
follow    → GET  <base>/imports/{id}          → status and counters; the client polls (`live-updates`)
correct   → GET  <base>/imports/{id}/rows     → CSV of all rows, with a reason column filled for the wrong ones
```

```mermaid
stateDiagram-v2
  [*] --> previewed
  previewed --> pending: start
  pending --> running: worker
  running --> done
  pending --> failed: no progress within the limit
  running --> failed: error, or no progress within the limit
```

## Contract (first task of the plan)

- One key for every route above (`rbac`).
- **One column list** in the backend: name, required, type, length for a code, example, help. The template, the parser, the
  help on the upload page (`GET <base>/imports/columns`), and the export headers read it.
- Preview answer: import id, counts (`new`, `existing`, `wrong`), warnings, and the first 100 wrong rows with row number,
  column, and message.
- `start` is 409 `import_has_errors` while one row is wrong. In the Group mode this holds for the whole file.
- `start` takes `existing`: `skip` (default) or `update`. A module that forbids an update offers `skip` only.
- Errors: 413 for a large file. 422 `validation_failed` with a detail code for a wrong kind of file, a missing column (named),
  or too many rows. 404 for another Company. 409 `invalid_state` for a second start or a running import.

## API

| Step | Work |
|---|---|
| Upload | multipart, own body limit, kind from the bytes (`file-upload`) |
| Check | decode, separator, header, row count, then each cell. Stop when `ctx` ends |
| Database checks | in batches with `= ANY(@keys)`: existing natural keys, and the ids behind names. Never per row (D09) |
| Duplicates inside the file | the first row wins; each later one is a wrong row that names the first |
| Start | conditional `UPDATE … WHERE status = 'previewed'`; a partial unique index refuses a second running import |
| New upload | replaces the unstarted previews of the same person in the same mode, under an advisory lock (`replace.go`). Two uploads at once leave one preview |
| Worker | loads the rows by id, checks the rights of the starter again, and checks the rows again: the data can be old |
| Write | one `INSERT … SELECT FROM unnest(…) … ON CONFLICT` per chunk, with the Company of the import row, and the counters in the same transaction |
| Audit | one entry for the start and one for the end, with counts, never with row data (S02, S28) |

- The payload of the job holds the import id only (J04).
- **All or nothing** is the default (owner, 2027-01-02). One wrong row locks the file: the button is disabled, and the server refuses the start. A warning locks nothing. A module that wants to store the
  right rows alone asks the owner first.
- The worker checks every row again before it writes. When one is wrong now, it writes nothing for that Company, and the run fails with the rows and their reasons. River does not try it again.
- The correction file holds all rows, not the wrong ones only. Nothing was stored, so a file without the right rows would lose them.
- With chunks, "nothing" needs more than one transaction can give. Check all rows before the first chunk, and decide in the design what a failure after it means.
- Match a stored record by a unique, not-null column that the user knows, for example the employee number. Never match a
  person by name.
- A balance or an amount never comes from a file without its own rules (S10, S12).
- An import creates no Account and sends no mail, unless the module design says so.
- After an import of more than 1 000 rows, run `ANALYZE` on the table.

## Tests

- [ ] The template with one filled row passes the check. The cases of `references/csv.md` §6.
- [ ] 100 rows with 3 wrong ones: a direct start is 409, nothing is stored, and the correction file has 100 rows with 3 reasons.
- [ ] A row that becomes wrong between the preview and the job: nothing is stored, and the run names the row.
- [ ] One row above the limit, and a file above the size: refused, nothing stored.
- [ ] Two parallel starts: one import. Another Company can start at the same time.
- [ ] The job runs twice, or stops after chunk 1 and runs again: no double row, right counters (J03).
- [ ] A dead run becomes `failed` after its limit, a late chunk writes nothing, and the next import starts (J11).
- [ ] Another Company: 404 on every route. Without the key: 403 on every route.
- [ ] The statement count of the check is the same for 20 and 2 000 rows of one batch size (T09).
- [ ] Group: a Company code that the actor may not use is a wrong row with the same text as an unknown code.
- [ ] Group: a Company key gives 403. A failure in one Company leaves the others correct.
- [ ] UAT: one file saved by Excel with Indonesian settings, and one from Google Sheets, with accents, quotes, a comma in a
      name, and an empty last line. All persons are invented.

## Plan rows

`contract` (migration, key, column list, DTO) → `be` template and preview → `be` start, worker, clean-up → `fe` server
functions and queries → `fe` wizard → `docs` → `qa`. An import with its wizard is a Full change.

## Anti-patterns

| Do not | Do instead |
|---|---|
| Write the rows in the request | a job; 202 |
| Put rows into the job payload | the id |
| Copy the header names into the web app | `GET <base>/imports/columns` |
| Return the raw error of a failed job | a fixed Indonesian text; the log holds the cause (E04) |
| Report "sudah ada di perusahaan lain" | nothing: it tells one Company about another |
| Fix a lost zero silently | a warning in the preview |
