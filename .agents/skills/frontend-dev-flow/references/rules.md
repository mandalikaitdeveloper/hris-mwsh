# Frontend SOP — Rule Index

Binding rules for `apps/hr-web`, `apps/employee-web`, `packages/ui`, `packages/web-core`, and `packages/api-client`. Skills, plans, and reviews cite the ID. Backend IDs are in `backend-dev-flow/references/rules.md`; every frontend
ID starts with `F`.

- **MUST** / **MUST NOT**: hard rule. A violation is a Critical finding.
- **SHOULD**: default. Deviate only with a code comment that gives the reason.
- **Enforced by**: `compiler` (`tsc`), `lint` (`bun run lint:web`), `build` (Start refuses server code in the browser
  build), `verify` (`frontend-verify`, with the grep id), `test`, or `review`.

**Server code** means `src/server/**`, `*.server.ts`, the body of a `.handler()` or `.server()`, and a server route.

## FA — Architecture

| ID | Rule | Enforced by |
|---|---|---|
| FA01 | MUST put feature code in `src/features/<feature>/`, named like the API module. Components sit in `components/`. Route files stay thin: URL state, loader, title, and the page component | verify 6i, review |
| FA02 | MUST call the API only from server code. The browser never calls it and never holds a token. No proxy that exposes it. The transfer of a file to a signed address of the storage is no API call: it has one file per feature, named in grep 6e (ADR 0024) | build, verify 6e |
| FA03 | MAY import another feature's schema, labels, queries, and components. MUST keep the dependencies acyclic | verify 6j |
| FA04 | MUST keep the direction: `schema`, `labels` → `server` → `functions` → `queries` → components → routes. A component imports a server function, never `*.server.ts`; a type-only import is allowed | build, review |
| FA05 | MUST import across folders of an app with `#/...`, and from a package with its name. No `../../` across features | verify 6s |
| FA06 | MUST use TanStack Query as the only client cache of server data. Keys come from the key factory in `<feature>.queries.ts`. In `hr-web` each key and each server function input carries the active context | lint (key), test, review |
| FA07 | MUST NOT keep request or user data in a module: no module-level `let`, empty `Map`, or `QueryClient`. The server shares a module between all people. `getRouter()` makes one `QueryClient` per server request and one per tab | verify 6o, review |
| FA08 | SHOULD keep a component under 300 lines. Split by responsibility | review |
| FA09 | MUST put code that both apps use into `packages/ui` (visual) or `packages/web-core` (logic). Session, navigation, shell, and routes stay in each app | review |
| FA10 | The browser enters the server through a server function. The only exception is a server route for what a server function cannot do: a stream (SSE), a file or CSV download by link, or a public health check. It sits in `src/app/bff.*` or `src/app/health.ts` and calls `requireOperation(...)` or `requireSession(...)` first | verify 6r, review |
| FA11 | MUST NOT import another app, or an app from a package. Direction: apps → `ui` → `web-core` → `api-client` | verify 6s, compiler |
| FA12 | MUST NOT put a business rule into a web app: no limit, quota, deadline, or status decision. A native client later calls `/me/*` without the web server (ADR 0005) | review |
| FA13 | `employee-web`: the service worker MUST store only the files of the build list and the offline page. It never stores a document, a server function answer, a photo, or a stream. `hr-web` has no service worker | verify 6t, test |
| FA14 | `employee-web`: a new version MUST wait until the user presses "Muat Ulang". No `skipWaiting()` during the install, and no reload by itself (DS-EMP06) | verify 6t, browser run |
| FA15 | MUST notice a newer release of the server: `serverFns.fetch` in `src/start.ts` is `createServerFnFetch`, and each answer carries `X-App-Build`. The strip of DS-EMP06 shows in both apps. An old tab gets a text, never a raw error | test, browser run |
| FA16 | MUST keep the JavaScript that a route loads at its start within the budget of `verify-bundle.ts`: 300 KB in `hr-web`, 240 KB in `employee-web`, gzip. A heavy part (chart, editor) loads when it is needed. Raise a budget only with a reason in the plan (`performance.md`) | verify-bundle |

## FT — TypeScript and React

| ID | Rule | Enforced by |
|---|---|---|
| FT01 | MUST NOT use `any`, `as unknown as X`, `@ts-ignore`, or a bare `@ts-expect-error`. A needed cast carries `// reason: ...` | lint, review |
| FT02 | MUST take API types from `@hris/api-client`. Never write a DTO type by hand | review |
| FT03 | MUST narrow unknown data (`JSON.parse`, browser storage, a message of another tab) with Zod or a type guard | review |
| FT04 | MUST write function components of React 19: `ref` as a prop, `<Context value>`, `use(Context)`. No `React.FC`, `forwardRef`, or class component. Hooks run at the top level | lint, review |
| FT05 | MUST NOT use `useEffect` to derive state, copy state, or read data. Use a `const`, an event handler, `key`, or a query. An effect serves an external system only and returns its cleanup | verify 6l, review |
| FT06 | MUST type props with a `Props` type. A callback prop is named `onX` | compiler, review |
| FT07 | MUST NOT add a state library. Shared UI state is a React context, created in a layout | review |
| FT08 | MUST key a list by the data id. Never the index | lint, review |

## FD — Data and contract

| ID | Rule | Enforced by |
|---|---|---|
| FD01 | MUST regenerate `packages/api-client` from `openapi.json`. Never edit `schema.d.ts` or `operations.ts` | verify |
| FD02 | MUST return only the fields that the page uses. The result of a server function and of a loader is visible in the browser. Never a token or a raw API answer | test, review |
| FD03 | MUST map every API result with `unwrap`, which throws `AppError`. 401 ends the session, 404 of a page record becomes `notFound()`. Never ignore `error`. A route error offers `router.invalidate()` | test, review |
| FD04 | MUST keep list state in the URL, parsed by a Zod schema in `validateSearch` whose fields fall back with `.catch()`. Mode `paged` keeps `page` and `limit` there too; the infinite modes do not | test, review |
| FD05 | MUST refresh through TanStack Query: after a mutation, invalidate only the related keys. Clear the whole cache on sign-in, sign-out, and session end. A switch of the active context needs no clear, because the key changes. Each feature sets `staleTime` when 30 s does not fit. Use `queryClient.query`; the `ensure*`, `fetch*`, and `prefetch*` methods are deprecated | verify 6d, test, review |
| FD06 | MUST run independent API calls in parallel. MUST NOT call the API in a loop | test, review |
| FD07 | MUST treat a loader and `beforeLoad` as code of both sides. A list starts with `startQuery`: the server waits, the browser does not. A page record is awaited. The component reads the query, not the loader data | browser run, review |
| FD08 | MUST format dates, numbers, and money through `@hris/web-core/format`. A moment takes its IANA zone from the data (ADR 0014) and shows WIB, WITA, or WIT. A calendar date (`DATE`) has no zone and is never shifted. Never use the zone of the browser or the server: the two would render different text, and a clock-in in Jayapura would show the hour of Jakarta | test, review |
| FD09 | MUST NOT calculate money or a balance in a web app. Show the value of the API | review |
| FD10 | MUST tell the other tabs of the app which query keys changed after a mutation, through the shared tab channel. The message holds the account id and keys, never data. A message of another account means a new sign-in: the tab loads again | test |
| FD11 | MUST send the `version` that the form opened with, and watch the record of an open edit form: a new `version` shows the banner of DS-M09 and keeps the draft. A list or a detail without a draft refreshes by itself | test |
| FD12 | MUST use SSE only for the screens that `ui.md` names, with polling as the fallback. An event only triggers a read | review |
| FD13 | MUST repeat a query only after a lost network (`no_connection`), at most twice. An answer of our server is final. A mutation never repeats by itself | test |

## FF — Forms

| ID | Rule | Enforced by |
|---|---|---|
| FF01 | MUST build a form with React Hook Form, `zodResolver`, and one Zod 4 schema in `<feature>.schema.ts`. The server function validates with the same schema | review |
| FF02 | MUST check each schema against the generated type with `satisfies z.ZodType<...>` | compiler |
| FF03 | MUST use the DTO field names (snake_case). No rename layer | review |
| FF04 | MUST NOT use `z.coerce.*`. Convert at the field; the URL schema falls back with `.catch()` | review |
| FF05 | MUST give each server function with an input a `.validator(schema)`. The guard runs before it. Client validation is UX only | test, review |
| FF06 | MUST map errors with `applyFormError`: details to fields, every other known error to the form message, an unknown one to the generic text | test, review |
| FF07 | MUST mutate through a POST server function with `useMutation`. A GET and a link never mutate | review |
| FF08 | MUST confirm an action that ends access or destroys data with `AlertDialog` | review |
| FF09 | MUST set `autoComplete` on a field about the signed-in person (WCAG 1.3.5), and `autoComplete="off"` on a field about another person. The browser of a shared HR computer would offer the identity number of one employee in the form of the next | review |

## FU — UI and accessibility

| ID | Rule | Enforced by |
|---|---|---|
| FU01 | MUST use the components of `@hris/ui` (shadcn/ui on Radix). No native control or raw table in an app. Data tables use TanStack Table 9 through the shared `DataTable`; `employee-web` uses cards or rows (DS-EMP03) | verify 6c |
| FU02 | MUST use semantic color tokens only | verify 6a, 6b, 6k |
| FU03 | MUST build mobile-first and full width. The page never scrolls sideways (DS-L01, DS-L05, DS-EMP02) | browser review |
| FU04 | MUST show loading, empty, error, and no-permission states for every data view (DS-M08). `employee-web` also shows no network (DS-EMP05) | test, review |
| FU05 | MUST make every control reachable by keyboard with an accessible name. A dialog and a sheet have a title | lint, review |
| FU06 | MUST NOT sort, filter, or page API data in the browser. The table changes the URL | test, review |
| FU07 | MUST map enum values in `<feature>.labels.ts` with `satisfies Record<..., string>`, so a new value fails the check | compiler |
| FU08 | MUST write UI text in business Indonesian by DS-W01 to DS-W10. Code, comments, and logs are English | verify 6v, review |
| FU09 | MUST give each page its own title in `head`. A navigation for a filter uses `resetScroll: false`, and the focus stays on the control | browser run, review |
| FU10 | MUST pass an axe check (WCAG 2.2 AA) in the UAT run of each screen. A target is at least 24 × 24 px, in `employee-web` 44 × 44 px | browser run |
| FU11 | MUST keep each sentence and each toast text of a feature in `<feature>.labels.ts` (`<FEATURE>_TEXT`), and a sentence of both apps in `UI_TEXT` of `@hris/web-core/messages`. A form message stays in the Zod schema. A button, field label, tab, and column header stays in the component, next to its action | verify 6x, review |
| FU12 | MUST take the text of an API error from `ERROR_TEXT`, which has one entry per code of the contract. A feature replaces a text with `<FEATURE>_ERRORS satisfies FeatureErrors`. An unknown code shows the neutral text with "Kode bantuan" | compiler, verify 6w, test |

## FS — Security

| ID | Rule | Enforced by |
|---|---|---|
| FS01 | MUST guard every server function: `operation(...)` for `/hr/*`, `sessionOnly` for `/me/*`. A server route calls `requireOperation(...)` or `requireSession(...)` first. A route guard, a hidden button, and a loader are UX only. A public one carries the comment `// public: <reason>` | verify 6q, 6r, test |
| FS02 | MUST keep the session in an httpOnly, Secure, SameSite=Lax `__Host-` cookie, one per app, read and written only in `src/server/session.ts`. Never in browser storage, a URL, or page data | verify 6f, test |
| FS03 | MUST NOT use `dangerouslySetInnerHTML` without an approved allowlist sanitizer. MUST NOT put user data into `href` or `src` without a scheme check | verify 6m, review |
| FS04 | MUST pass a redirect target through `safeRedirect`: same-origin relative path only | test |
| FS05 | MUST NOT expose a secret. A variable with the prefix `VITE_` is public. No source map is public | verify-bundle, review |
| FS06 | MUST show a generic text for unknown errors and 5xx. `errorBoundary` logs the real error once on the server with the request id | test, review |
| FS07 | MUST keep `createCsrfMiddleware` in the `requestMiddleware` of `src/start.ts`, for server functions and for every method except GET and HEAD | verify 6u, review |
| FS08 | MUST set the CSP with a nonce, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, and the other security headers in `src/start.ts`. Every answer of the server code sends `Cache-Control: no-store` | browser run, review |
| FS09 | MUST NOT send a status, balance, total, owner, permission, or, in `employee-web`, a person or Company from client state. A client id is validated with `z.uuid()`; the API checks its scope. The client time, location, and photo are claims | review |
| FS10 | MUST send one `Idempotency-Key` per opened form for each S11 mutation. A retry reuses it with the same body. A new form gets a new one | test |
| FS11 | MUST keep personal data out of URLs, logs, and error reports. A search text that can hold a name or an identity number travels in a POST server function | test, review |
| FS12 | MUST name an operation, not a key: `operation("POST /hr/divisions")`, `can(rights, "POST /hr/divisions")`. The map comes from the contract (H08). No key text in frontend code | verify 6p, compiler |
| FS13 | MUST declare each environment variable in `src/server/env.ts` with a Zod schema. A missing one stops the server code with its name | verify 6e, review |
| FS14 | MUST remove personal data from the device at sign-out, session end, and account change: query cache, other tabs, and each browser store. No personal data in `localStorage`, `sessionStorage`, IndexedDB, or Cache Storage | test, browser run |
| FS15 | MUST NOT send more to an error or speed report than: route pattern, error class, file and line of our build, release, request id, metric and value. No message, address, field value, or person (ADR 0020) | test, review |
| FS16 | MUST show an identity number, a salary, a bank account, and health data masked. The API masks it: a full value that the browser hides is already leaked. "Tampilkan" calls its own POST operation, which the API can audit (ADR 0017). The value stays in `useState`, never in the query cache, and goes away on "Sembunyikan", in a hidden tab, and when the page closes | test, review |

## FQ — Tests and quality

| ID | Rule | Enforced by |
|---|---|---|
| FQ01 | MUST write tests first for server functions, schemas, key factories, and helpers (Vitest project `server`) | review |
| FQ02 | SHOULD add component tests (Vitest project `ui`) for behavior risk only: permission, submit and error states, keyboard | review |
| FQ03 | MUST mock only the network boundary: a fake `fetch` in a server test, the server functions in a component test. No mock of Start, Router, or Query internals | review |
| FQ04 | MUST test each server function and server route without a session (401) and without the right (403). A `sessionOnly` one has no 403 test | test |
| FQ05 | MUST NOT skip, `.only`, or weaken a test or a check to get green | review |
| FQ06 | MUST use the live Orca browser under the harness `orca` with a desktop, else Playwright. Run without asking. MUST ask before an E2E run that writes to a database without `_uat_` (`docs/testing/browser-ui.md`) | review |
| FQ07 | MUST assert the number of API calls: one per list or detail besides the session read, no call per row. MUST assert the `Idempotency-Key` for S11 mutations | test |
