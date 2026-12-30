# Reliability

Rules: FA15, FD03, FD13, FS06, FS10, FS15, DS-M07, DS-M10. Tried on 2026-12-31 in Chromium with two builds of the example, a stopped
server, an API that answers 503, and a missing file.

## What fails and what the user gets

| Failure | What the code sees | Result |
|---|---|---|
| Network lost, web server down | `fetch` throws → `no_connection` | a read repeats twice, then "Coba Lagi"; a save is uncertain (DS-M07) |
| Proxy answers 502 to 504 | an HTML page → `unavailable` | the text for maintenance, never the HTML |
| API down or in maintenance | 5xx through `unwrap` | the text of the code with a help code |
| New release, function still there | another `X-App-Build` | it works; the strip offers "Muat Ulang" |
| New release, function gone | Start answers 500 with English text → `app_outdated` | "Aplikasi sudah diperbarui." The save did not happen, and the draft stays |
| New release, file of a route gone | the router loads the page again, once, then `RouteError` | works after the reload |
| Defect in a component | no `AppError` | the generic text; the message stays out of the page |
| The user signs in with another account in a second tab | the tab channel (FD10) | the tab loads again |

`createServerFnFetch` in `@hris/web-core/server-fn-fetch` makes rows 1, 2, 4, and 5; `unwrap` makes row 3. Without it, the raw text of the exception goes to the
form, and a missing function reads like a lost network.

- The reload of the router happens after the navigation, so an open form was asked first (DS-O05). A `React.lazy` part inside a page has
  no such reload: put it into `CatchBoundary`.
- Keep the files of the last release on the server until the next one. Then an open tab still finds its parts.
- Add a field to the input of a server function as optional for one release. An old tab still sends the old shape.

## Boundaries

1. **Section:** each `useQuery` shows its own error with "Coba Lagi". The rest of the page works.
2. **Widget** that can crash alone, such as a chart: `CatchBoundary`.
3. **Route:** `defaultErrorComponent`, inside the shell, so the user can go somewhere else.
4. **Root:** the same component. It must not need the session or a query.

## Save once

- The button is disabled while the save runs. That stops a double click, not a second request: S11 needs the key (FS10), and an edit
  needs `version` (FD11).
- A mutation never repeats by itself. The user decides after the text about the uncertain result.
- A create without a key can exist after a lost answer. Its text sends the user to the list first
  (`division.labels.ts` in the example).

## Session end with an open form

The app warns 2 minutes before the session ends, with "Tetap Masuk" and "Keluar" (ADR 0019, text in `ux-writing.md`). "Tetap Masuk"
is one normal read. Without an answer, the first 401 opens the sign-in page, and the draft is lost: no draft goes into a browser
store (FS14). A background read must not extend the idle time (S31, `live-updates`). The
first sign-in job builds the warning; the example does not show it.

## Errors from the browser (ADR 0020)

A public POST server function `reportClientErrorFn` writes one log line. The schema is the filter (FS15):

```ts
export const clientReport = z.strictObject({
    kind: z.enum(["error", "chunk", "vital"]),
    route: z.string().max(120), // the route id, "/(app)/c/$companyId/divisions/", never the address
    name: z.string().regex(/^[A-Za-z]{1,40}$/), // the class of the error, or LCP, INP, CLS
    at: z.string().regex(/^\/assets\/[\w.-]+:\d+:\d+$/).optional(), // our own file, never a message
    value: z.number().nonnegative().optional(),
    build: z.string().max(40),
});
```

Send each different error once per page load, and never report a failed report.
