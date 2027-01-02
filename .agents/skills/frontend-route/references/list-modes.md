# Infinite list modes

Use only when `ui.md` names the mode. The code passed the type check with TanStack Query 5.109 and TanStack Virtual 3.15. The list
operation of an infinite mode answers a `CursorPage` (ADR 0028). Company and feature names are examples.

## Query options

```ts
type Filters = Omit<DivisionSearch, "page" | "limit">;

feed: (context: ActiveContext, filters: Filters) =>
    infiniteQueryOptions({
        queryKey: [...divisionQueries.all(context), "feed", filters],
        queryFn: ({ pageParam, signal }) =>
            listDivisionsFn({ data: { context, search: { ...filters, cursor: pageParam } }, signal }),
        initialPageParam: undefined as string | undefined,
        getNextPageParam: (last) => last.next_cursor ?? undefined,
    }),
```

- The key sits below the root key of the feature, so one `refresh` covers both modes.
- `undefined` from `getNextPageParam` means the end.
- A refetch reads every loaded page again. A long feed therefore needs a short page or `maxPages`. `maxPages` drops the first
  pages and needs `getPreviousPageParam`; the API has no cursor back. So leave it out, and record that in `ui.md`.
- The URL schema of such a screen has no `page`, `limit`, or `cursor`.

## Component

```tsx
const feed = useInfiniteQuery(divisionQueries.feed(context, filters));
const rows = useMemo(() => feed.data?.pages.flatMap((page) => page.items) ?? [], [feed.data]);
```

```tsx
<p aria-live="polite">{formatNumber(rows.length)} divisi dimuat</p>
{feed.hasNextPage && (
    <Button variant="outline" disabled={feed.isFetchingNextPage} onClick={() => void feed.fetchNextPage()}>
        {feed.isFetchingNextPage ? "Memuat..." : "Muat Lagi"}
    </Button>
)}
```

- The button is always there: keyboard and screen reader need it. An `IntersectionObserver` on the last row may press it for
  the user. Load one page per intersection, and none while a page loads.
- Never load all pages in an effect.
- Say how many rows are loaded. The API gives no total.
- A failed next page keeps the rows and shows an `Alert` with "Coba Lagi" below them.

## `infinite-virtual`

```tsx
const box = useRef<HTMLDivElement>(null);
const virtual = useVirtualizer({
    count: rows.length,
    getScrollElement: () => box.current,
    estimateSize: () => 44,
    getItemKey: (index) => rows[index]?.id ?? index,
    overscan: 8,
});
```

- Only for hundreds of rows on one screen. The browser search (Ctrl+F) no longer finds the hidden rows.
- Set `aria-rowcount` to `-1` (unknown total), and `aria-rowindex` on each row.
- The virtual body belongs into the shared `DataTable` of `packages/ui`, not into a feature. Its pager is one replaceable part. Neither infinite mode
  is built yet.
