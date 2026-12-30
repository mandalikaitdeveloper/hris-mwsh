# Performance

Rules: FA16, FD05, FD06, FD07, DS-EMP10. HR staff keep `hr-web` open all day; an employee opens `employee-web` on a slow phone at the
gate. A page that waits there means a queue.

## Targets

| What | Target | Where it is measured |
|---|---|---|
| LCP, INP, CLS | at most 2.5 s, 200 ms, 0.1 at the 75th percentile, phone and desktop apart (<https://web.dev/articles/vitals>) | real users, by the report of ADR 0020 |
| JavaScript at the start of a route | 300 KB in `hr-web`, 240 KB in `employee-web`, gzip | `verify-bundle.ts`, in the gate |
| LCP and layout shift of a new screen of `employee-web` | the same limits, once, with 150 ms delay, 1.6 Mbps, and a 4 times slower CPU | a production build in the browser run |

The browser run uses the mobile preset of Lighthouse
(<https://github.com/GoogleChrome/lighthouse/blob/main/docs/throttling.md>). A lab run finds a regression; it does not prove the target,
and it cannot measure INP. Measured on 2026-12-31 with the example: 201 KB for the sign-in page, 216 KB for a list with a form, and
131 KB for an empty employee page. The budgets leave room for one feature, not for a second library. At 1.6 Mbps, 240 KB take about 1.2 s.

## How

- **Split:** each route file is its own part already. Load a chart, an editor, or a PDF part with `React.lazy`. Do not split a small form.
- **Import** a named part, never a whole icon or date library. Look at the size of a new package before you add it.
- **One round trip:** the loader starts every query of the page at once (FD06). The server sends the HTML with the rows (FD07), so LCP does
  not wait for the JavaScript.
- **Preload:** `defaultPreload: "intent"` loads a page when the pointer rests on its link. A phone has no pointer: it loads at the touch.
  Never preload all links of a list: each one is an API read.
- **Fonts:** WOFF2 from the app, Latin only (about 7.5 KB per weight). Use at most four weights and preload one.
- **Lists:** a page of at most 100 rows needs no virtual list. Above that: `infinite-virtual` (`frontend-route`).
- **Images:** width and height always, and `loading="lazy"` below the first screen. The API makes the small photo.
- **Files:** the server sends hashed files with `max-age=31536000, immutable`, and each page with `no-store` (seen in the example).
  Never put a build id into the JavaScript: it renames every file on each release (tested; `src/lib/app-build.ts`).
- **Render:** measure with the React profiler before you add `useMemo` (`react.md`).

Add more when: a CDN when real users outside Java miss the LCP target; HTTP streaming of a page when one slow query holds back the others.
