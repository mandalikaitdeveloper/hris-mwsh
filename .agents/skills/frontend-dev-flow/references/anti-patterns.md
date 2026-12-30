# Frontend anti-patterns

| Do not | Do | Rule |
|---|---|---|
| `fetch(API_URL)` in a component, loader, or hook | a server function; the API call sits in `<feature>.server.ts` | FA02 |
| `process.env.API_URL` in a loader | a loader also runs in the browser: read `env` in server code | FS13 |
| `VITE_` before the name of a secret | no prefix; the value would be in the browser build | FS05 |
| `beforeLoad` as the only check | `operation(...)` or `sessionOnly` on each server function | FS01 |
| An own `start.ts` without `createCsrfMiddleware` | put it into `requestMiddleware`: the built-in check is off then | FS07 |
| `createServerFn().inputValidator(...)` | `.validator(schema)`; the old name does not exist in 1.170 | FF05 |
| A server function with GET and a name in its input | `method: "POST"`: the input of a GET is in the URL | FS11 |
| Return the whole API answer | name the fields that the page uses | FD02 |
| `"use server"`, `"use client"`, `next/*`, `react-router-dom` | `createServerFn`, `@tanstack/react-router` | FA02 |
| `export const queryClient = new QueryClient()` | make it in `getRouter()` | FA07 |
| `let currentUser` or an empty `new Map()` in a module | router context, query cache, or a React context | FA07 |
| Personal data or a token in `localStorage` | the cookie; personal data stays in memory | FS02, FS14 |
| `useEffect(() => setTotal(a + b), [a, b])` | `const total = a + b` | FT05 |
| `useEffect` with a server function and `useState` | `useQuery` | FT05 |
| `useEffect` that resets a form for another record | mount the form with `key={id}`, or mount it when it opens | FT05 |
| A loader that starts a list with `void query(...)` | `startQuery`: on the server it must wait, or the hydration differs | FD07 |
| `prefetchQuery`, `ensureQueryData`, `fetchQuery` | `queryClient.query(options)` | FD05 |
| `router.invalidate()` after a mutation | `refresh(featureQueries.all(context))` | FD05 |
| `reset()` in an `errorComponent` | `router.invalidate()`: only it runs the loader again | FD03 |
| A query key without the active context | the key factory: `["division", context, ...]` | FA06 |
| The active Company in a context, a store, or a cookie | the URL; a second tab can show another Company | FA06 |
| `X-Company-Id` as a proof of access | a claim: the API checks it on each request | FS09 |
| A filter in `useState` | `validateSearch` and `navigate({ search })` | FD04 |
| `.sort()` or `.filter()` on one page of rows | change the URL and let the API do it | FU06 |
| `useReactTable`, `getCoreRowModel()` | Table 9: `useTable` with `tableFeatures(...)`, inside the shared `DataTable` | FU01 |
| Columns or `data ?? []` created in each render | module scope or `useMemo`: the table compares by reference | FU01 |
| `useState` per form field | React Hook Form with `zodResolver` | FF01 |
| `z.coerce.number()` | convert at the field, or read a fallback with `.catch()` in the URL schema | FF04 |
| `values: query.data` in `useForm` | copy the record when the form opens: a refetch would replace the draft | FD11 |
| `form.watch()` for one value | `useWatch({ control, name })` | FT04 |
| `toast.error(...)` | `FormAlert` above the submit button, or an `Alert` | DS-M01 |
| `isPending` as the only guard against a second submit | also the `Idempotency-Key` | FS10 |
| `crypto.randomUUID()` in the click handler | once when the form or dialog mounts | FS10 |
| "Gagal" after a lost answer | an uncertain outcome with "Kirim Ulang" | DS-M07 |
| `new Date().toLocaleString()` in markup, or a fixed `Asia/Jakarta` | the formatters of `packages/web-core` with the zone of the data | FD08 |
| `new Date("2027-08-17")` for a calendar date, then a zone | `formatDate("2027-08-17")`: a date is never shifted | FD08 |
| `{error.message}` on the screen | `errorText(cause)` | FU12 |
| A sentence in JSX | `<FEATURE>_TEXT` in `labels.ts` | FU11 |
| A full identity number hidden with CSS or cut in the browser | the API masks it | FS16 |
| `Math.random()` for an id | `useId()` | FD08 |
| `React.FC`, `forwardRef`, `defaultProps`, class components | a function with a `Props` type; `ref` is a normal prop | FT04 |
| `key={index}` for data rows | the id of the record | FT08 |
| `cache.put(...)` in the service worker | the list of the build only | FA13 |
| `skipWaiting()` during the install | wait for "Muat Ulang" | FA14 |
| A rule such as "too late" or "quota left" in a web app | the API decides and answers it | FA12 |
| `as unknown as Row`, `data!` | narrow with Zod or a type guard | FT01 |
