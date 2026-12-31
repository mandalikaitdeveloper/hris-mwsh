# 0007 Frontend layout and state owners

Status: Accepted 2026-12-30. Built 2026-12-31.

## Context

Without fixed owners, the same data ends up in a query cache, a store, and a form, and the copies drift.
On a server, state in a module leaks between users.

## Decision

**Layout.** Each app has the same shape.

```
apps/<app>/src/            # <app> = hr-web or employee-web
├─ app/                      # file routes (routesDirectory: "app"); thin
│  ├─ __root.tsx  (auth)/  (app)/
├─ features/<feature>/       # named like the API module
│  ├─ <feature>.schema.ts    # Zod: URL state and forms
│  ├─ <feature>.labels.ts
│  ├─ <feature>.server.ts    # calls the API; server only
│  ├─ <feature>.functions.ts # createServerFn: the only door from the browser
│  ├─ <feature>.queries.ts   # key factory and queryOptions
│  └─ components/
├─ components/layout/       # the shell and the navigation of this app
├─ lib/                      # browser-safe helpers
└─ server/                   # session, env, and thin wrappers of @hris/web-core

packages/ui/src/             # components/ (primitives, form fields, DataTable), styles.css (tokens)
packages/web-core/src/       # API client factory, error mapping, operation guard, formatting
```

**State.** Each kind of state has one owner.

| State | Owner |
|---|---|
| Server data | TanStack Query |
| Filter, sort, tab, cursor, and in `hr-web` the active context | URL |
| Form values and form errors | React Hook Form with Zod |
| UI state of one component | `useState` |
| UI state across components (sidebar, theme) | A React context |

**Data path.** Route loader or component → `queryOptions` → server function → `*.server.ts` → API.

- A server function checks the session and the operation first. A route guard is UX only (FS01).
- `getRouter()` makes one `QueryClient` per server request and one per browser tab.
- After a mutation, only the related queries are invalidated.
- Sign-out, session end, and an account change clear the cache. In `hr-web`, query keys carry the active context.

## Consequences

- One extra hop inside the web server during SSR.
- Search text with a name goes in a POST server function, so it reaches no URL or access log.

## Revisit when

- React Server Components in TanStack Start become the documented default for data reads.
