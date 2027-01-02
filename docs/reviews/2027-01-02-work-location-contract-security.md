# Security review: work locations, track contract

Date: 2027-01-02 · Commit: `1a0983e` · Scope: `git diff origin/dev HEAD -- apps/api` without `regions.tsv` (T15, T4 to T7, T17, T18) ·
Reviewer: a Claude Code session that did not build the code · Status: CLOSED (SR1 fixed in `ebf17e8`, SR2 in `1edacb7`, SR4 in `d3348d6`; SR3 in the README, approved by the user; SR5 accepted)

The packages `geocode` and `geozone` have their own closed gate. This review checks only how the module `location` uses them.

Operations reviewed: 18 new ones, 9 in each mode: list, add, get, replace, deactivate, activate, delete, `/places`, `/regions`. Also two
changed ones: `GET /hr/group/setup` and `GET /hr/group/companies/options`.

## 🔴 Must fix

None found.

## 🟡 Should fix

| ID | Severity | Rule | Location | Disposition |
|---|---|---|---|---|
| SR1 | medium | D12, D14, AB2 | `apps/api/internal/modules/location/queries.sql:14` | fixed: `ebf17e8` |
| SR2 | low | H02 | `apps/api/internal/modules/location/dto.go:120` | fixed: `1edacb7`. Zero-width characters stay allowed, as in `company` |
| SR3 | low | S11 | `docs/modules/location/README.md:195` | fixed: two rows in the README, approved by the user on 2027-01-02 |
| SR4 | low | licence, ADR 0029 | `apps/api/migrations/embed.go:8` | fixed: `d3348d6` embeds both files; the notices of the libraries are a step before the first deploy |
| SR5 | low | S09 | `apps/api/internal/platform/geocode/geocode.go:118` | accepted risk: ADR 0029 has the reason |

### SR1: a change that waits for the lock answers 404 after a change of the district

- **Evidence.** `LockLocation` joins `locations` with the region tables and ends with `FOR UPDATE OF l`. A scratch test held a
  change of `district_code` in an open transaction. A `PUT` with the old version then waited for the row. After the commit it answered
  404 `not_found`, "Lokasi tidak ditemukan.". The Location exists.
- **Cause.** PostgreSQL reads the new version of the locked row, but keeps the joined district of the old one. So the join gives no row. [Certain]
  for the answer, [Likely] for the cause.
- **Limits of the fault.** The same test with a change of the name or the village answered 409 `stale_version`. `DELETE` and
  `deactivate` answered 409 in each case. No data is lost or wrong.
- **Consequence.** AB2 expects 409 `stale_version`. The second person reads that the Location is gone and can drop the form.
- **Proposed fix.** Lock the row with a statement without a join. Then read it with `GetLocation`, which takes a new snapshot. Add the
  test first: one change of the district, and one waiting `PUT`.

### SR2: the texts of a Location accept control characters

- **Evidence.** `LocationInput.Resolve` only trims. `POST` answered 201 for the code `A\nB` and for a name with `\x01`, `\x1b`, `\r`.
  It answered 201 for a code, a name, and an address of zero-width characters only. It also accepted `BASE` plus a zero-width space beside
  `BASE`.
- A NUL character answers 422, not 500, because `apps/api/internal/platform/apierror/apierror.go:98` maps the code 22021. That answer
  names no field (FF06).
- The modules `company` and `auth` refuse these characters: `apps/api/internal/modules/company/dto.go:250`.
- **Consequence.** A person with the write key stores a code or a name that a list, and later a report, shows wrong.
- **Proposed fix.** Refuse `unicode.IsControl` in `code`, `name`, `phone`, and `address`. Keep the line feed in `address`, as
  `company` does. Do the same for `q` of the list. Zero-width characters are not control characters. `company` accepts them too, so that is
  a separate decision.

### SR3: the S11 row does not name the status operations

- **Evidence.** The row says "nothing is sent or posted; the unique code refuses a repeated add". It covers `POST` add.
- `POST .../deactivate` and `.../activate` change a status. S11 asks for a row with the operation, the date, the guard, and the tests.
- The guard exists. One statement checks the status and the version. Ten parallel deactivations gave one 200, nine 409, and one audit entry.
- **Proposed fix.** Add the six `POST` operations to the row: add by the unique code, the status steps by the state guard. Name the date and
  the T8 tests. The user approves the row.

### SR4: the licence notices of the data do not travel with the programs

- **Evidence.** `embed.go` embeds `regions.tsv`, but not `LICENSE-wilayah` or `LICENSE-kodepos`. The MIT text asks for the notice in each
  copy. The repository holds both files.
- ADR 0029 says that the licence notice of the `tzf` data (ODbL) stays with the program. A search of `apps/api` found no such notice.
- **Consequence.** A deployed binary carries the data without its notice.
- **Proposed fix.** Embed both files. Add one notice for the data of `tzf`, or name the place of the notices in the deploy steps.

### SR5: a kept search answer tells that somebody searched the same text

- **Evidence.** `Search` returns a kept answer before the limit of one call per second. The cache has no Company in its key.
- So a fast answer, or a 200 right after another search, shows that the exact text was searched within 24 hours.
- **Consequence.** Small. The person must guess the whole text, and the text is the address of a workplace. The answer is public map data.
- **Proposed fix.** Accept it and record the reason. ADR 0029 chooses one cache for the process.

## Points of the be-geo record, "For the contract track"

| Point | Result |
|---|---|
| S15, AB3: 20 per Account, 100 per address | done: `service_search.go:25`; `TestTheLimitsOfASearch` |
| H02: `q` of `/places` 3 to 200 | done: `handlers_search.go:23`, also after the trim; `TestARefusedSearchSendsNothing` |
| Stop the start when `geocode.New` fails | done: `app.go`; `TestAWrongSettingOfTheAddressSearchStopsTheStart` |
| `ErrUnavailable` to 503, the limit error passes | done: `errors.go`; `TestAFailingServiceAndASecondSearchInOneSecond` |

## Special checks

- **Access.** Each operation calls `Require` first, with the key of its route. An actor with every key of the scope except the needed one got
  403 (scratch test). An unknown and an inactive Company answered 404 in both modes. Another audience got 401.
- **Isolation.** The policy is forced. `hris_app` holds `SELECT`, `INSERT`, `DELETE`, and column `UPDATE` on `locations`, and only `SELECT`
  on the four region tables. The list filters by `company_id`. Its `LATERAL` joins read region tables only, and rename each column.
  Limit, code, and name errors count one Company.
- **`to_tsquery`.** 878 652 words, built from every letter and digit of Unicode, caused no error (UTF8, `en_US.UTF-8`). A word keeps
  letters and digits only, at most 6 words, at most 64 characters.
- **Cost of the region search.** The slowest word set here took about 33 ms alone. 120 parallel calls took 0.56 s on 10 connections.
  The builder measured 72 ms. Judgement: acceptable with 120 calls per minute. It uses the 10 s statement limit, not the 5 s of `ListRead`. No
  change is needed.
- **Races.** See the table below.
- **Address search.** One call per second for the application, 5 s limit. The transaction ends before the call, and a test sees no held
  connection. No log or audit entry holds the text. `GEOCODER_URL` is read at the start only.
- **Text fields.** Lengths count characters in the DTO and in the `CHECK`. Spaces only are refused. A text of 500 four-byte characters is saved.
  NUL, bad UTF-8, and a bad cursor gave 422 or an empty result, never 500. See SR2.
- **S28.** Audit entries hold ids, field names, and status names only.
- **Migrations.** The region tables are read only for the application. The Go migration uses bound arrays. A test runs `Down` and `Up` and
  compares the catalog. The licence files exist, see SR4.

### Races

Each row holds the first writer in an open transaction. The second writer waits and then answers.

| First, committed | Then `PUT` | Then `DELETE` | Then deactivate |
|---|---|---|---|
| change of name or village | 409 stale | 409 stale | 409 stale |
| change of district | **404 (SR1)** | 409 stale | 409 stale |
| deactivate | 409 invalid state | 409 stale | 409 invalid state |
| delete | 404 | 404 | 404 |

At 499 Locations, 8 parallel adds gave one 201 and seven 409. The total was 500. Ten parallel adds of one code gave one 201 and nine 409.

## Checklist

1. Access: pass. Gaps in the tests of the rules are in the list below.
2. SQL: pass. Bound values, a fixed sort column, no `LIKE`, no query in a loop. The statement-count test of the list is missing (T8).
3. Input: SR2.
4. Data in answers and logs: pass.
5. Configuration and dependencies: pass. `.env.example` names both settings. `govulncheck` passed in the T18 run, not run again here.
6. Jobs and integrations: pass. No job. The outbound call runs outside a transaction.
7. Company isolation: pass. SR5 is a small signal outside the database.
8. Fraud and integrity: SR1, SR3. No amount, balance, posted record, export, or upload.
9. Sessions and cost: pass. The two searches have limits per Account and address.

## Coverage (owasp.md)

- Idempotency: found: SR3.
- Race conditions: found: SR1.
- N+1: not found: one statement for each page and search, and one count for each Company of the setup summary. No test counts the list.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except the items below.
- OWASP-A05, API3: found: SR2.
- API1: found: SR5.

## Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| POST add | ok | ok (unique) | ok | ok | ok (radius, point) | n/a | SR2 |
| PUT | ok | ok (version) | ok | ok | ok | n/a | SR2 |
| POST status | ok | ok (state guard) | ok | ok | n/a | n/a | n/a |
| DELETE | ok | ok (version) | ok | ok | n/a | n/a | n/a |

## Tests of the rules and abuse cases

| Item | State |
|---|---|
| BR1 to BR11, BR15 to BR19, AB1, AB3, AB4 | tested in the API |
| BR12, BR14, BR13 in the web app (AC13 to AC15) | T10, T13, and the UAT |
| BR13 in the API | tested with the search off; a save does not call the service |
| AB2 | only one writer after the other; parallel test in T8 |
| AB5, AB6 | tested in `geocode`; the module tests a 502 as 503 |

## What T8 must do

- T07: two parallel changes with one version (AB2). Change against deactivate, and delete against change.
- T07: the waiting `PUT` after a change of the district (SR1), if the fix has not added it.
- T07: two parallel adds at 499. Parallel adds of one code and of one name.
- T08: 10 parallel deactivations and activations: one change, one audit entry.
- T09: statement counts of the list with 1 row and with 50 rows, in both modes. Count the region search too.
- T10: the isolation of T4 covers the owner pool and `hris_app`. Keep it, and add the two searches with a foreign Company.

## Limits

- The scratch tests ran through `go test -overlay` from `/tmp/work-location/sec/`. The repository holds none of them.
- Only the tests of this review ran. The full suite was not run again.
- The `to_tsquery` test depends on the locale of this machine. The server of a deploy can differ.
- Not tested: a deactivation of a Company between the check and the commit of a Group write. The check takes no lock.
- The licence texts were not compared with their sources. The web app was out of scope. The public address service was not called.
