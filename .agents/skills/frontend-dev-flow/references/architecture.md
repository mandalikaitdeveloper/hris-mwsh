# Frontend architecture

Decisions: ADR 0001 (stack), 0005 (client apps), 0007 (layout and state owners), 0008 (active context), 0010 (sessions).
All paths are planned; `templates/example` shows them.

## Files of an app

```
apps/<app>/
  vite.config.ts             Start (routesDirectory: "app"), Nitro, Tailwind, React
  vitest.config.ts           projects `server` and `ui`
  src/start.ts               request id, security headers, CSRF check, error boundary of all server functions
  src/router.tsx             getRouter(): one QueryClient per server request and per tab
  src/routeTree.gen.ts       generated; never edit it
  src/app/                   file routes: __root.tsx, (auth)/, (app)/, bff.* server routes (FA10)
  src/lib/app-build.ts       the release that made this page (FA15)
  src/server/env.ts          every environment variable with its schema (FS13)
  src/server/session.ts      the cookie of this app, the API client of this request, the actor
  src/server/operation.ts    operation(...), sessionOnly, requireOperation(...) for this app
  src/components/layout/     shell, navigation, route error and not-found page
  src/features/<feature>/
    <feature>.schema.ts      Zod: URL state, forms, input of each server function
    <feature>.labels.ts      enum → text, <FEATURE>_TEXT (sentences), <FEATURE>_ERRORS (FU11, FU12)
    <feature>.server.ts      calls the API and picks the fields; server only
    <feature>.functions.ts   createServerFn with its guard: the door from the browser
    <feature>.queries.ts     key factory and queryOptions
    components/*.tsx
```

## Packages

| Package | Holds | Never holds |
|---|---|---|
| `packages/ui` | primitives, form fields, `DataTable`, `styles.css` with the tokens | a feature, a server call, a business rule |
| `packages/web-core` | API client factory, `unwrap`, `AppError`, guard factory, `can`, query client, tab sync, `safeRedirect`, formats, `messages.ts`, `createServerFnFetch` | a cookie name, a route, a name of an app |
| `packages/api-client` | generated types and the operation map | code written by hand, except `index.ts` |

Direction: apps → `ui` → `web-core` → `api-client`. An app never imports the other app, and a package never imports an app
(FA11). Session, navigation, shell, and routes stay in each app.

## What runs where

All code runs on both sides unless something limits it. A loader and `beforeLoad` run on the server for the first page and in
the browser for each navigation.

| Limit | Use for |
|---|---|
| `*.server.ts` | API calls of a feature. The build fails when browser code imports it |
| `import "@tanstack/react-start/server-only"` | a server file with another name, for example `src/server/env.ts` |
| `createServerFn(...).handler(...)` | the browser gets a call, never the code of the handler |
| `createServerOnlyFn(...)` | one server function value in a file that both sides read, for example `requireOperation` |
| `createIsomorphicFn().server(...).client(...)` | a different body per side |

`src/server/operation.ts` and `*.functions.ts` are read by the browser build. Start removes the `.server()` and `.handler()`
bodies there, and then the server imports that nobody uses. So such a file uses a server import only inside these bodies. In
the development server a wrong import becomes a mock with a message in the console. The build is the proof.

## Read path

1. The loader calls `startQuery(queryClient, queryOptions)`. The server waits, so the HTML holds the rows. The browser does
   not wait, and the table shows its own loading state.
2. The query calls the server function: directly on the server, by `fetch` in the browser.
3. `operation(...)` reads the session and checks the right for the active context. Then the validator checks the input.
4. `<feature>.server.ts` calls the API with `X-Company-Id` and returns named fields. The API decides (S09).
5. The component calls `useQuery` with the same options and reads the same cache.

## Write path

1. React Hook Form validates with the Zod schema and calls `useMutation` with a POST server function.
2. The server function checks the session, the right, and the same schema again.
3. On success: a toast, then `refresh(key)` for this tab and the other tabs (FD05, FD10).
4. On an error the function throws `AppError`. The form shows it at the field or above the submit button (FF06).

## Errors

- `unwrap` in `packages/web-core` is the one place that reads an API error. It makes an `AppError` with status, code, field
  details, request id, and the text of `messages.ts`.
- `ERROR_TEXT` in `messages.ts` has one text per code of the contract. A new code fails the type check there (tested). It needs the
  `enum` of `ErrorBody.code` in `openapi.json`.
- `appErrorAdapter` in `src/start.ts` carries it to the browser. Without the adapter only the message arrives.
- `errorText(cause, <FEATURE>_ERRORS)` is the only way to a text on the screen. Every other failure: `reliability.md`.
- `errorBoundary` in `src/start.ts` turns every other error into the generic text and logs it once (FS06).
- A refused server function answers HTTP 200 with the error in the body. Read the outcome from the log, not from the access
  log. A server route answers with the status of the error.

## Size and boundaries

- A feature component stays in its feature until a second feature needs it. Then its look moves to `packages/ui` and its logic to
  `packages/web-core`. A package takes data and callbacks as props; it never calls a server function.
- One component has one job: a list, a form, a dialog. A page component only connects the URL with them.
- A native client shares the API, the contract, and the texts of `messages.ts`, not the components. So a rule or a text that only the
  web app knows is a gap for it (FA12).

## Why not another way

- **An API call from the browser**: the browser would hold a token, and one XSS bug would leak a session.
- **Loader data as the store**: the router and the query cache would hold two copies. The loader only starts the query.
- **React Server Components for reads**: not the documented default of TanStack Start yet. ADR 0007 names the trigger.
- **A state library**: server data would lose its expiry, deduplication, and invalidation.
- **A business rule in the BFF**: a later native app calls `/me/*` without it (ADR 0005).
