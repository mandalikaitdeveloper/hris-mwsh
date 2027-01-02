import { CodeBadge } from "@hris/ui/code-badge";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import { StatusBadge } from "@hris/ui/status-badge";
import { errorText } from "@hris/web-core/app-error";
import { keepPreviousData, useInfiniteQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { MapPin, SearchX } from "lucide-react";
import { useEffect, useMemo, useRef } from "react";
import { LOCATION_KIND, LOCATION_STATUS, LOCATION_TEXT, STATUS_TONE, TIME_ZONE } from "../location.labels";
import { locationLink, type Place } from "../location.mode";
import { locationQueries } from "../location.queries";
import { type LocationSearch, toFilters } from "../location.schema";
import type { LocationRow } from "../location.server";

type Props = {
    place: Place;
    search: LocationSearch;
    onSearch: (next: Partial<LocationSearch>) => void;
    mayAdd: boolean;
};

const column = columnHelper<LocationRow>();
const columnsOf = (place: Place) =>
    column.columns([
        column.accessor("name", {
            header: "Nama",
            meta: { sortable: true, identifier: true },
            cell: ({ getValue, row }) => (
                <Link
                    {...locationLink(place, row.original.id)}
                    className="rounded-sm font-bold wrap-anywhere text-primary focus-visible:ring-2 focus-visible:ring-ring"
                >
                    {getValue()}
                </Link>
            ),
        }),
        column.accessor("code", { header: "Kode", cell: ({ getValue }) => <CodeBadge>{getValue()}</CodeBadge> }),
        column.accessor("kind", { header: "Jenis", cell: ({ getValue }) => LOCATION_KIND[getValue()] }),
        // The line breaks of an address show as spaces. A long one breaks at the width of the shared table.
        column.accessor("address", { header: "Alamat" }),
        column.accessor("regency_name", { header: "Kabupaten/Kota" }),
        column.accessor("time_zone", { header: "Zona Waktu", cell: ({ getValue }) => TIME_ZONE[getValue()] }),
        column.accessor("status", {
            header: "Status",
            cell: ({ getValue }) => (
                <StatusBadge tone={STATUS_TONE[getValue()]}>{LOCATION_STATUS[getValue()]}</StatusBadge>
            ),
        }),
    ]);

const FEED_TEXT = {
    loaded: LOCATION_TEXT.loaded,
    loading: LOCATION_TEXT.loadingMore,
    more: LOCATION_TEXT.loadMore,
    failed: LOCATION_TEXT.moreFailed,
};

export function LocationTable({ place, search, onSearch, mayAdd }: Props) {
    const filters = toFilters(search);
    const { mode, companyId } = place;
    const columns = useMemo(() => columnsOf({ mode, companyId }), [mode, companyId]);
    const list = useInfiniteQuery({ ...locationQueries.list(place, filters), placeholderData: keepPreviousData });
    const rows = useMemo(() => list.data?.pages.flatMap((page) => page.items), [list.data]);
    const box = useRef<HTMLDivElement>(null);
    const filterKey = JSON.stringify(filters);
    // A changed filter starts the list again, so the scroll box of the table goes back to the top.
    useEffect(() => {
        box.current?.querySelector('[role="region"]')?.scrollTo({ top: 0 });
    }, [filterKey]);
    const filtered = filters.q !== undefined || filters.kind !== undefined || filters.status !== undefined;
    return (
        <div ref={box} className="min-w-0">
            <DataTable
                name="locations"
                label={LOCATION_TEXT.title}
                columns={columns}
                rows={rows}
                getRowId={(row) => row.id}
                nameOf={(row) => row.name}
                detail={{ link: (row, icon) => <Link {...locationLink(place, row.id)}>{icon}</Link> }}
                sort={filters.sort}
                // The default stays out of the address (FD04).
                onSort={(sort) => onSearch({ sort: sort === "-name" ? "-name" : undefined })}
                onReload={() => void list.refetch()}
                busy={list.isPlaceholderData}
                // A failed next page is the `failed` of the feed: the rows stay.
                error={
                    list.error && !list.isFetchNextPageError
                        ? { text: errorText(list.error), onRetry: () => void list.refetch() }
                        : undefined
                }
                feed={{
                    count: rows?.length ?? 0,
                    hasMore: list.hasNextPage,
                    loading: list.isFetchingNextPage,
                    failed: list.isFetchNextPageError,
                    onMore: () => void list.fetchNextPage(),
                    text: FEED_TEXT,
                }}
                empty={<Empty filtered={filtered} mayAdd={mayAdd} />}
            />
        </div>
    );
}

function Empty({ filtered, mayAdd }: { filtered: boolean; mayAdd: boolean }) {
    const Icon = filtered ? SearchX : MapPin;
    const hint = filtered ? LOCATION_TEXT.noMatchHint : mayAdd && LOCATION_TEXT.emptyHint;
    return (
        <div className="flex flex-col items-center gap-2">
            <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <p className="font-bold">{filtered ? LOCATION_TEXT.noMatch : LOCATION_TEXT.empty}</p>
            {hint && <p className="text-muted-foreground">{hint}</p>}
        </div>
    );
}
