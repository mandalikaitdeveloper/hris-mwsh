# React 19 patterns

Rules: FT04–FT08, FA07, FD08. Working code: `../templates/example/apps/hr-web/src/features/division/components/`.

## Component

- A named function with a `Props` type. One main component per file, and the file name in kebab case.
- No `React.FC`, `defaultProps`, or `forwardRef`: `ref` is a normal prop.
- A callback prop is named `onX`. Slots are `children` or a prop of type `ReactNode`.
- Hooks run at the top level, never after an early return. Split the component when a hook needs data that may be missing.

## Choose the tool

| Need | Use |
|---|---|
| A value from props or state | a `const` in the render |
| Open panel, selected tab, chosen row | `useState`; a union such as `{ kind: "form" } \| { kind: "deactivate" }` for panels that exclude each other |
| Server data | `useQuery` with the options of `<feature>.queries.ts` |
| Filter, sort, cursor | the URL (`frontend-route`) |
| Form values | React Hook Form (`frontend-forms`) |
| Fresh state for another record | `key={record.id}`, or mount the component when it opens |
| Reaction to a click | the event handler, not an effect |
| One value per opened dialog, for example an idempotency key | `useState(() => crypto.randomUUID())` |
| UI state for a subtree | a context with a hook that throws outside its provider |

## Effects (FT05)

`useEffect` connects to something outside React: a DOM API, a `BroadcastChannel`, a timer, a service worker. It returns its
cleanup. Everything else has a better place:

```tsx
// Wrong: a derived value, one render late
useEffect(() => setLabel(`${code} · ${name}`), [code, name]);
// Right
const label = `${code} · ${name}`;

// Wrong: no cache, no abort, and a race between two answers
useEffect(() => { void listDivisionsFn({ data }).then(setRows); }, [data]);
// Right
const divisions = useQuery(divisionQueries.list(context, search));
```

`useEffectEvent` (React 19.2) reads the newest props inside an effect without a new subscription.

## Context

React 19 renders the context itself as the provider and reads it with `use`:

```tsx
export const RefreshContext = createContext<Refresh | null>(null);

export function useRefresh(): Refresh {
    const refresh = use(RefreshContext);
    if (!refresh) throw new Error("useRefresh needs the signed-in layout");
    return refresh;
}
// in the layout: <RefreshContext value={refresh}>...</RefreshContext>
```

Server data and list state never go into a context (FT07).

## Same text on both sides (FD08)

The server and the browser must render the same output. A difference throws away the HTML of the server.

- No `Date.now()`, `new Date()`, or `Math.random()` in the render. Take the time from the server, and its zone from the data (FD08).
- No `Intl` with `style: "currency"`: Bun writes "Rp1.500.000" and Chromium puts a space after "Rp" (tested). Use `formatRupiah`.
- No `typeof window` branch in the render. Use `<ClientOnly fallback>` or `useHydrated()` of `@tanstack/react-router`.
- `useId()` connects a label with its field.
- A list that the loader starts uses `startQuery`, so the server and the first browser render see the same data.
- A button works only after the hydration. A form has `method="post"`, so an early submit puts no value into the URL.

## Memo

Write plain code first. `useMemo` and `useCallback` have two reasons only: a measured cost, or a value that is compared by
reference. The columns of a `DataTable` and the value of a context are such values. The React Compiler is not part of the
stack.

## Loading and failure

- `useQuery` with its own loading, error, and empty state is the default (FU04).
- `useSuspenseQuery` fits a page whose loader waits for the data, for example an object page.
- A route error goes to `RouteError`. A widget that may fail alone sits in `CatchBoundary` of `@tanstack/react-router`.
- Load a heavy part, for example a chart, with `React.lazy` and `<Suspense>`.
