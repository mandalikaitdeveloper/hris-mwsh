---
name: frontend-route
description: 'TanStack Router routes and query cache: active context in the URL, URL list state, loader, query keys and options, pagination or infinite mode, invalidation, error and pending pages. Use for a new page, filter, sort, tab, or stale data: "tambah halaman", "filter hilang".'
---

# Frontend: Routes, URL State, and Query Cache

Rules: FA01, FA06, FA07, FD04, FD05, FD07, FD13, FU09, FS11. Read `frontend-dev-flow` first.
Working code: `../frontend-dev-flow/templates/example/apps/hr-web/src/` → `app/(app)/`, `features/division/`, `router.tsx`.

## 1. Address

| App | Address | Meaning |
|---|---|---|
| `hr-web` | `/c/$companyId/<feature>` | work inside one Company |
| `hr-web` | `/group/<feature>` | setup work for several Companies (needs a setup reason, ADR 0008) |
| `employee-web` | `/<feature>` | the own rows; no Company and no person in the URL |

- The folder is `src/app/` (`routesDirectory: "app"`). Groups in brackets are not part of the URL: `(auth)`, `(app)`.
- The name in `createFileRoute` holds the group: `"/(app)/c/$companyId/divisions/"`. The generator writes it.
- `src/routeTree.gen.ts` is generated. Never edit it.
- The active context comes only from the URL: `company(companyId)` or `group`. Never copy it into a context or a cookie
  that another tab reads (DS-HR03).
- A switch of the Company is a navigation to the same list. It drops the object id, filters, sort, and page (DS-HR04).

## 2. URL state

```ts
export const divisionSearch = z.object({
    status: z.enum(["active", "inactive"]).optional().catch(undefined),
    sort: z.enum(["name", "-name"]).optional().catch(undefined),
    ...addressPlace, // page and limit, from #/lib/list-place
});
```

- `toPlace` fills the defaults, and `pagerOf` joins the place to the pager of the table. Page 1 and a default stay out of the URL.

- Pass the Zod 4 schema directly to `validateSearch`. No adapter package. A bad value falls back; it never breaks the page.
- Write with `navigate({ search: (prev) => ({ ...prev, ...next }), resetScroll: false })`.
- A change of search, filter, sort, or rows per page goes to page 1. Each one except the last also clears the selection (`useSelection`).
- A search text that can hold a name or an identity number stays out of the URL (FS11): `useState`, a delay of 300 ms, and a
  POST server function. It is part of the query key, which stays in memory.

## 3. Query options

```ts
export const divisionQueries = {
    all: (context: ActiveContext) => ["division", context] as const,
    list: (context: ActiveContext, search: DivisionSearch) =>
        queryOptions({
            queryKey: [...divisionQueries.all(context), "list", search],
            queryFn: ({ signal }) => listDivisionsFn({ data: { context, search }, signal }),
        }),
};
```

- Every value that `queryFn` reads is in the key. In `hr-web` the active context comes second, directly after the feature.
- In `employee-web` the factory has no context: `["leave", "list", search]` is an example.
- Pass the `signal`: a request that nobody needs any more stops.
- `createQueryClient` of `packages/web-core` repeats only a lost network, and ends the session on a 401.

## 4. Route file

```tsx
export const Route = createFileRoute("/(app)/c/$companyId/divisions/")({
    validateSearch: divisionSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, params, deps }) =>
        startQuery(context.queryClient, divisionQueries.list(company(params.companyId), deps)),
    head: () => ({ meta: [{ title: "Divisi · HRIS" }] }),
    component: DivisionsPage,
});
```

- **List:** `startQuery`. The server waits for the answer. The browser opens the page at once. A plain `void query(...)`
  also on the server makes the first browser render differ from the HTML (tested).
- **Page record:** await it, and turn a 404 into the not-found page:

```ts
loader: async ({ context, params }) => {
    const options = divisionQueries.detail(company(params.companyId), params.divisionId);
    await context.queryClient.query(options).catch((cause: unknown) => {
        if (cause instanceof AppError && cause.status === 404) throw notFound();
        throw cause;
    });
},
```

- The component reads the query, not `useLoaderData`: `useQuery({ ...options, placeholderData: keepPreviousData })`.
- `defaultPreloadStaleTime: 0` in `router.tsx` leaves the freshness to the query cache.
- `beforeLoad` holds UX guards only (FS01).

## 5. List modes (FD04)

| Mode | URL holds | Query |
|---|---|---|
| `paged` (default) | filters, sort, page, limit | `useQuery` with `keepPreviousData` |
| `infinite` | filters, sort | `useInfiniteQuery`, a button "Muat Lagi", an `aria-live` count |
| `infinite-virtual` | filters, sort | the same, with TanStack Virtual, for long lists that the user scans |

The user picks the mode per screen, and `ui.md` records it. Code for the two infinite modes: `references/list-modes.md`.
The API answers a `paged` list with `total`, `page`, and `limit` (ADR 0028), and an infinite list with `next_cursor` (ADR 0004).

## 6. After a mutation

- `const refresh = useRefresh()`, then `refresh(divisionQueries.all(context))`. It invalidates the key here and in the other
  tabs (FD05, FD10).
- No optimistic value for a status, a balance, money, or a right.
- Do not use `router.invalidate()` for data. It is the retry of a route error.
- A 401 of any query clears the cache and opens `/login?reason=ended&redirect=<page>`.

## 7. Pages for states

| Case | Shown by |
|---|---|
| The list failed | the error state of the table with "Coba Lagi"; title and filters stay |
| The page record failed | `RouteError`, `defaultErrorComponent` of the router; the retry is `router.invalidate()` |
| 403 | "Anda tidak memiliki akses ke halaman ini", without the name of a record |
| Not found, or a Company of somebody else | the not-found page (DS-HR06) |
| A loader that waits | `pendingComponent` with a skeleton of the page, from its own `*-skeleton` file. The router loads that file with every page (FA16) |

## Check

- [ ] Reload, back, and a shared link give the same list.
- [ ] Two tabs show two Companies without mixing.
- [ ] No name, email, or token in the URL.
- [ ] A test for the schema fallbacks and the key factory. The browser console has no hydration error.
