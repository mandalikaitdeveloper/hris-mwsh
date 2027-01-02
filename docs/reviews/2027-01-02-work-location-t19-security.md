# Backend Security Review: work location, T19 (`GET …/places/at`)

- Reviewed range: `08db754..408b78f`.
- Reviewer: the building session (claude-sonnet-5-6). The orchestrator session read the code again and gave the dispositions. The CODE review by another model family is a separate gate.
- Result: no must-fix finding. Gate closed.

## Dispositions

| ID | Severity | Disposition |
|---|---|---|
| F1 | Low | accepted for the API: its own log holds no query. T22 sends the point by POST (FS11). T14 adds the rule "a proxy logs no query" to `docs/conventions/operations.md` |
| F2 | Info | accepted: the text fills the form only after a press, and React shows it as text |
| F3 | Info | accepted: the limits per Account and per address bound the cost |
| F4 | Info | accepted: ADR 0029 decided the shared cache |

## Evidence of the review

### Must fix
None.

### Should fix
None that blocks. No finding was fixed during the gate.

### Notes (not fixed, for the coordinator)
1. **F1, low (S03, S28, FS11).** `apps/api/internal/modules/location/routes.go`: the design (api.md) sends `latitude`
   and `longitude` as a query of a GET. The API log holds no query (tests prove it). A proxy access log in front of the
   API can record the URL, and the point can be the position of an HR person's device. Options: accept it (the point is
   that of a workplace), or forbid query logging at the proxy. The server function of T22 must use POST (FS11).
2. **F2, info (S23, AB12).** `geocode/reverse.go`: the street passes the label check, which refuses control characters
   (category Cc) only, as api.md says. A bidirectional or zero-width character (Cf) passes, as in `/places`. It fills
   the form only after a second press (BR30).
3. **F3, info (S22).** `location/queries.sql` `FindRegionsByNames`: one scan of `villages`, about 33 ms
   (`the query plan of the gate`). At most 10 names and 210 keys; 20 calls per minute per Account and 100 per
   address bound it. A cached external answer still runs the query.
4. **F4, info.** The cache is shared by all Companies, now also for points. A fast answer can show that somebody asked
   for the same point (5 decimals). ADR 0029 accepts this for texts; the answer is public map data.

### Coverage (owasp.md)
- Idempotency: n/a: a read; it changes nothing.
- Race conditions: not found: no state change; the cache has a mutex that never spans the call; `-race` passed.
- N+1: not found: one query for all candidates; statement count equal for 1 and 6 candidates (`place_at_http_test.go`).
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10 (exceptions below).
- OWASP-A03: n/a: no dependency changed (`govulncheck` passed anyway).
- OWASP-A09 / API8: note F1.
- API10: note F2.

### Checked, no issue
- Access: each operation declares its key and `Require` is first. Each key alone, no session, employee session,
  other-mode key (`access_http_test.go`).
- Company: limit, then Company, then point, then call. Foreign Company 404 as `hris_app` and on the owner pool; an
  inactive Company 404 in the Group mode; no outbound call (`isolation_search_test.go`, `place_at_http_test.go`).
- SSRF (S21): fixed host from the setting, literal paths, coordinates only as parameters, dial check, no redirect.
- Outbound (C04, S23, D03): 5 s, 256 KB, typed fields, no open transaction during the call.
- SQL (D04): one array parameter; no text is added to the query.
- Input (H02): range on both values; NaN and Singapore are 422 at `point`; wrong or missing input is 422.
- Logs (S03): no coordinate, road, or name in a log or an error (tests in `geocode` and `location`).
- Audit (S02, S28): none, because nothing changes.
- Region (AB12): only rows of the own tables are offered; the postal code of the service is never read.

### Abuse-case walk
| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| GET /hr/locations/places/at | ok (S09) | ok (read) | ok (403, 401) | ok (404) | ok (range, 422) | n/a | n/a |
| GET /hr/group/companies/{company_id}/locations/places/at | ok | ok (read) | ok | ok (404) | ok | n/a | n/a |

### Test limits
- The RED runs used stubs. No separate mutation run removed one guard at a time.
- The shared counter per client address with `/places` is not tested across the two paths. The Account counter is
  (`TestATextAndAPointShareTheirLimits`); both come from one `placesLimit` value.
