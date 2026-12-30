# 0007 Frontend layout and state owners

Status: Accepted 2026-12-30. Not built yet.

## Context

Without fixed owners, the same data ends up in a query cache, a store, and a form, and the copies drift.
On a server, state in a module leaks between users.

## Decision

**Layout.**

```
apps/web/src/
├─ app/                      # file routes (routesDirectory: "app"); thin
│  ├─ __root.tsx  (auth)/  (hr)/  (me)/
├─ features/<feature>/       # named like the API module
│  ├─ <feature>.schema.ts    # Zod: URL state and forms
│  ├─ <feature>.labels.ts
│  ├─ <feature>.server.ts    # calls the API; server only
│  ├─ <feature>.functions.ts # createServerFn: the only door from the browser
│  ├─ <feature>.queries.ts   # key factory and queryOptions
│  └─ components/
├─ components/{ui,layout}/   # shared primitives; sidebar, top bar, object page
├─ lib/                      # browser-safe helpers
└─ server/                   # session, API client per request, env, error mapping
```

**State.** Each kind of state has one owner.

| State | Owner |
|---|---|
| Server data | TanStack Query |
| Active context, filter, sort, tab, cursor | URL |
| Form values and form errors | React Hook Form with Zod |
| UI state of one component | `useState` |
| UI state across components (sidebar, theme) | A React context |

**Data path.** Route loader or component → `queryOptions` → server function → `*.server.ts` → API.

- A server function checks the session and the operation first. A route guard is UX only (FS01).
- `getRouter()` makes one `QueryClient` per server request and one per browser tab.
- After a mutation, only the related queries are invalidated.
- Sign-out, session end, and an account change clear the cache. Query keys carry the active context.

## Consequences

- One extra hop inside the web server during SSR.
- Search text with a name goes in a POST server function, so it reaches no URL or access log.

## Revisit when

- React Server Components in TanStack Start become the documented default for data reads.
