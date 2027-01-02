# Frontend Security Review — work location, track fe

- Reviewed commit: `6c3742c` (`git diff b925f77 6c3742c -- apps/hr-web packages`, without `features/location/map`), app `hr-web`.
- The map folder, its policy, and its worker have their own closed gate: `2027-01-02-work-location-fe-map-security.md`.
- Reviewer: a session that did not build the code (claude-sonnet-5-6).
- Entry points reviewed: 24 server functions of `location.functions.ts`, each with `operation(...)` of the call that it makes. No server route.
- Result: no must-fix finding. One low, should fix. Two notes.
- Status: **CLOSED**.

## Findings

| ID | Severity | Rule | Place | Scenario | Fix | Disposition |
|---|---|---|---|---|---|---|
| F1 | Low, should fix | FD05, DS-O05 | `apps/hr-web/src/features/location/components/location-page.tsx:52-57`, `location-form-editor.tsx:105`, `location-actions.tsx:57` | A late answer of Tambah or Hapus moves a person who left the page | Navigate only while the page of the request is still mounted | fixed in `1041086` |
| F2 | Note | FD11, `live-updates` → Always | `apps/hr-web/src/features/location/location.queries.ts:36` | The 60 s poll of an open form does not stop after 403 or 404 | Make `refetchInterval` false after 401, 403, or 404 | fixed in `d8c3cdd` |
| F3 | Note | `privacy.md` §3 | `docs/modules/location/README.md:124` | The tile service is not named as a receiver for the position of the device | Add it to the row, and to ADR 0029 → Consequences | fixed by the orchestrator in the module docs and ADR 0029 |

### F1 — A late answer moves the person to a page that they left

**Problem.** `onSuccess` is an option of `useMutation`, so TanStack Query runs it also after the component unmounts.
`onSuccess` calls `onSaved` or `onRemoved`, and each of them calls `navigate` with `replace: true`.

**Scenario.**

1. Sari presses "Tambah" in PT A. The answer is slow.
2. Sari leaves through "Buang perubahan?" and opens PT B.
3. The answer arrives. The app goes to the new record of PT A and replaces the current history entry.

Hapus does the same with the list of PT A. The active Company changes without a press.

**Evidence.** `/tmp/work-location/sec-fe/query-probe.mjs` unsubscribes a `MutationObserver` before the answer. The option `onSuccess` still ran.
The navigation itself is read from the code [Likely]. It was not repeated in a browser.

**Limit of the risk.** The person has the right for both pages. A sign-out, a session end, and an account change load the page again, so nothing crosses accounts.
A draft on the next page keeps its "Buang perubahan?" question.

**Proposed fix (test first).** Keep a mounted ref in `LocationObjectPage`. Skip `navigate` when the page is gone. Keep the toast and the refresh.

### F2 — The poll of an open form does not stop

**Problem.** `watch` has a fixed `refetchInterval`. `live-updates` says that a poll stops after 401, 403, or 404.

**Scenario.** Another person deletes the Location, or HR loses the write key. The open form asks again each 60 s and shows no notice.

**Evidence.** The same probe: a query that answers 404 ran 10 times in 200 ms with a 20 ms interval. After unmount it ran 0 more times.

**Risk.** No data leaks. Each call passes the guard and the API, and `X-Background-Read` leaves the session end as it is.
401 ends the page through `createQueryClient`. The polls of `organization` and `company` have the same form.

### F3 — The tile service learns the area of the device position

**Problem.** "Lokasi Saat Ini" moves the map to the position (`map-engine.ts:145`). The tile numbers then show the neighborhood of the device.
The README names the location service of the browser and Nominatim only. ADR 0029 speaks of "the area around the workplace".

**Risk.** An HR person who presses the button away from the workplace sends the own neighborhood and IP address to the tile service.

**Proposed fix.** Add the tile service to the receivers of that row. Say in ADR 0029 that the area can be the one of the device.

## Checked, no finding

**Authorization and input**

- Each of the 24 functions names the operation of its mode. The guard runs first, then the schema (`location.functions.ts`).
  `location.functions.test.ts:98-112` proves for each one: no session is 401, and a missing right is 403, both without an API call.
- Each schema uses `z.uuid()` for ids and a maximum for texts. `z.object` drops unknown fields, so a body cannot carry a status or an owner.
- The Company from the browser is a claim. The Company mode sends it as `X-Company-Id`, the Group mode as the path. The API checks both (closed gate).
- A param that is no id gives the not-found page: `loadRecord`, `checkId`, `CompanyGate`. A bad `?company=` falls back to no Company.
- A Location of another Company is 404, then `NotFoundPage`.
- Rights against the matrix: read opens the pages and the navigation. Write shows Tambah, the form, both status actions, both searches, and the position.
  Delete shows Hapus. A page reached by its address is behind `OperationGate`.

**Data and cache**

- Each query key holds the context and the Company. `LocationList`, `LocationTable`, and `LocationForm` have a key per Company or record.
- Sign-out and session end call `queryClient.clear()` and load the page again.
- The answers name their fields (FD02). The tab message holds query keys with Company ids only.
- GET inputs hold ids, filters, the name or code search, and the region search. The address search, the address, the phone, and the position travel in a POST body.
- The region search is a GET with free text of at most 64 characters. It asks for a village, a district, or a postal code. No personal data.
- No location code writes to `localStorage`, a tab title, or a log. `DataTable` stores the column layout only.

**Position and address (T21, T22)**

- The position is read only in the click handler, with `maximumAge: 0`. Nothing watches the device.
- A late position or address changes nothing after a newer press, a change of the point, a save, or the end of the page.
  The Company, the record, and the account change each end the page. Component tests cover these cases.
- The suggestion lookup has `gcTime: 0`. Nothing changes in the form before "Pakai Alamat Ini".
- A failed input leaves no coordinate in the log. `/tmp/work-location/sec-fe/zod-probe.ts` ran the real schemas: each issue holds a path, a limit, and a message, no value.
- `api.ts` logs only the class of a failed call, never its address.

**Content, redirects, and errors**

- The text of the API and of the address service renders as React text. No `dangerouslySetInnerHTML`, no `href` from data.
- No `back` parameter. The links are typed routes with ids. Nothing takes a redirect target from the URL.
- Errors show `errorText` with the texts of the feature. An unknown error becomes the generic text.
- `Permissions-Policy` on port 3221 is `geolocation=(self)`. `apps/employee-web/src/start.ts:31` keeps `geolocation=()`.
- `zod-jitless.ts` is the first import of `router.tsx`. The policy of the built app has no `unsafe-eval` (`start.test.ts`).

**Integrity**

- The submit button is disabled while a save runs and after a saved answer. Each other button has `type="button"`.
- The confirm dialog ignores a second submit. Each change sends its `version`.
- A lost answer of Tambah shows "Status penyimpanan belum pasti" and reads the list again. No `Idempotency-Key`, as `README.md` → SOP decisions says.

## Checklist

- Authorization: checked. Active context: checked. Input: checked. Data to the browser: checked.
- Session and origin: unchanged. Content and redirects: checked. Errors and logs: checked.
- Integrity: checked; F1 is about the page after the answer. PWA: n/a, `hr-web` only.
- Uploads: n/a. Packages: `bun audit` found no vulnerability. `verify-greps` had no hit.

### Coverage (owasp.md)

- Idempotency: accepted decision for Tambah, deactivate, and activate.
- Race conditions: not found in the web app; the version goes with each change.
- N+1: not found.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10.

## Evidence

- `bunx vitest run src/features/location src/start.test.ts src/server/env.test.ts src/server/worker-policy.test.ts --maxWorkers=2`: 18 files, 468 tests passed.
- `curl -I http://localhost:3221/login`: the headers of the dev server.

## Limits

- No signed-in run in a browser. The URL, cache, and late-answer claims come from the code and the tests.
- No call of the public address search.
- No new build, so `verify-bundle.ts` did not run. The dev policy differs from the built one.
