# Frontend Security Review — CSV import of Locations, track fe

- Reviewed commit: `fb6f3a6`, app `hr-web`. Reviewer: the building session (claude-sonnet-5-6).
- Status: **CLOSED**. One low finding, fixed in `67ff6b5`. Four notes.
- N1 goes to the owner as a separate job: it is older than this track and holds for the whole app.


Scope: the commits of the track on `255fc6c..fb6f3a6` (2bf7c6d, 17a6235, 0215967, 22e5d10, 15cf76b, 67ff6b5, fb6f3a6). Files of the merges (`apps/api/**`) are out of scope.
Entry points reviewed: 12 server functions, 4 routes, 0 server routes. Paths below: `I/` = `apps/hr-web/src/features/location/import/`, `W/` = `packages/web-core/src/`.

## Must fix
None open.

## Should fix
None open. One finding was fixed in this session:
- F1 (FF05, FS06, low): a broken or missing `context`, a missing `file`, or a body that is no form made an upload answer 500 `internal`, with an error log. It is 422 `validation_failed` now (`W/guards.ts:8`, `I/import.schema.ts:45`). Test: `I/import.functions.test.ts` → "a refused form of an upload".

## Notes, no change in this track (low)
- N1 (pre-existing, whole app): every other server function answers 500 `internal` for an input that its validator refuses (`errorBoundary`, `W/request-scope.ts`). No data leaks and no API call happens. It fills the error log. It needs an app-wide change.
- N2: the server reads at most 1 MB + 16 KB of an upload before it knows that there is no session. The web server has no rate limit; the API limits uploads (S15).
- N3: for a `chunked` body above the limit, Bun prints "Request body exceeded maxRequestBodySize" with a snippet of the built server code. It holds no request data.
- N4: the first read of the status page is also a background read (`I/import.mode.ts`), so it does not move the idle end. This is on the safe side of S31.

## Checks
| Check | Where | Result |
|---|---|---|
| Guard before input, 12 of 12 | `I/import.functions.ts:8,13,18,23,28,33,38,43,48,53,58,63`; `W/server/authorize.ts:19-22` | pass; tests "without a session: 401 and no API call" per function |
| Operation of each mode matches the call of the handler | same lines; contract keys `location:import` / `location_setup:import` on all 12 | pass; tests "every right except the one of its operation" and "rights of the other mode only" |
| Validator on each function (uuid, choice, context) | `I/import.functions.ts:9…64`; `I/import.schema.ts:18,24` | pass |
| No status, count, or owner from the client | start sends `existing` only, `I/import.server.ts` `start` | pass |
| Start without `Idempotency-Key` | contract has none; the API starts only a preview (api.md → Import) | pass for the web; race proof is the API's |
| Upload path list | `apps/hr-web/src/start.ts:14,20-24` exact `pathname` | pass; built server: suffix, trailing slash, encoded id, id in a query → 413 |
| Body limit: other paths | `start.ts:11,23-24` | pass; built server: 65 KB → 413, 100 B chunked → 413 |
| Body limit: upload paths, also chunked | `apps/hr-web/server.ts:7` | pass; built server: 1 MB + 20 KB and 8 MB chunked → 413; 1 MB + 1 byte → AppError 413 |
| Body without `Content-Length` | HTTP/1.1 without length and without `chunked` has no body; `start.ts:24` refuses a body without a length | pass |
| CSRF | `start.ts:33,76` | pass; built server: cross-site upload → 403 |
| Without the key: UI | list button `components/location-list.tsx:55,67`; `OperationGate` in the 4 routes | pass; built server with a stub without the keys: 3 wizard pages show "tidak memiliki akses", the list has no "Impor" link |
| Without the key: calls | server functions → 403 and no API call | pass (tests) |
| Company of another person | header from the validated context, `I/import.server.ts:74`; the API decides; 404 → "Impor ini sudah dihapus" | pass |
| Bad id in the address | `loader: checkImportId` in both `$importId` routes | pass: not-found page before any call |
| Named fields to the browser (FD02) | `I/import.server.ts:16-60` | pass; test "the status returns the named fields only" |
| Text of a file on the screen | `I/components/wrong-rows.tsx`, `check-step.tsx` (ignored columns); React text only; no `href` from data; greps 6m | pass; test with `<b>` in a reason |
| Name of the file of the person | replaced by `impor.csv`, `I/import.server.ts:13,68`; shown only in the own drop zone; not logged | pass |
| Polling after the end of a session | `I/import.queries.ts:9,28-29` stops on 401, 403, 404; `W/query-client.ts` ends the session on `unauthenticated` | pass |
| Polling in a hidden tab or after the page closed | TanStack default; test "a page that closed stops its poll" | pass |
| Late answer after the page closed | callback of one call, `upload-page.tsx`, `use-download.ts` | pass |
| Cache after a change of the Company | keys carry the context, `I/import.queries.ts:14`; upload page keyed by `companyId` | pass (FA06) |
| Cache after sign-out or account change | `queryClient.clear()` (`use-signed-in.ts:9`, `page-session.ts:60`, `W/end-session.ts:22`) | pass |
| Downloads: type and disposition | `apps/hr-web/src/server/report.ts` `csvFile`; no header of the API passes; `nosniff` `start.ts:67` | pass; test "the download … is a file with the bytes of the API" |
| Downloads: file name | fixed names, `use-download.ts:8` | pass |
| Formula signs in a CSV | the API writes the file; the web passes bytes | not checked here: API track |
| Personal data in a URL or a log | GET inputs hold context and uuid only; upload is POST; no log in the import code | pass |
| Redirects | only typed `linkOptions`, `I/import.route.ts` | pass |
| CSP, cookie, secrets | no change of the policy or cookie in the track; `verify-bundle.ts` ok | pass |
| Packages | no change of `package.json` or `bun.lock`; `bun audit`: no vulnerability | pass |
| Service worker | hr-web has none | not applicable |

Checks of the guard script changed no rule: the form guard is now `form.operation(...)`, so grep 6q reads it. The script did not know `uploadOperation(`.
Coverage of OWASP: by exception — A01, A03, A04, A05 covered by the rows above; no gap found in the web track.
