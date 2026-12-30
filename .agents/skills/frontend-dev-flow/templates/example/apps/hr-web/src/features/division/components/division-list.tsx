import { Button } from "@hris/ui/button";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import type { ActiveContext } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { formatNumber } from "@hris/web-core/format";
import { can, type Rights } from "@hris/web-core/rights";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { DIVISION_STATUS, DIVISION_TEXT } from "../division.labels";
import { divisionQueries } from "../division.queries";
import { type DivisionSearch, divisionSearch } from "../division.schema";
import type { DivisionRow } from "../division.server";
import { DeactivateDialog } from "./deactivate-dialog";
import { DivisionForm } from "./division-form";

type Props = {
    context: ActiveContext;
    rights: Rights;
    search: DivisionSearch;
    /** Writes the list state to the URL. */
    onSearch: (next: Partial<DivisionSearch>) => void;
};
type Panel = { kind: "form"; division?: DivisionRow } | { kind: "deactivate"; division: DivisionRow };

const STATUS_FILTERS = [undefined, "active", "inactive"] as const;
const column = columnHelper<DivisionRow>();

export function DivisionList({ context, rights, search, onSearch }: Props) {
    const [panel, setPanel] = useState<Panel>();
    const divisions = useQuery({ ...divisionQueries.list(context, search), placeholderData: keepPreviousData });
    const mayCreate = can(rights, "POST /hr/divisions");
    const mayEdit = can(rights, "PATCH /hr/divisions/{id}");

    const columns = useMemo(
        () =>
            column.columns([
                column.accessor("name", {
                    header: "Nama Divisi",
                    cell: ({ getValue }) => <span className="font-bold">{getValue()}</span>,
                }),
                column.accessor("status", {
                    header: "Status",
                    enableSorting: false,
                    cell: ({ getValue }) => DIVISION_STATUS[getValue()],
                }),
                column.accessor("employee_count", {
                    header: "Jumlah Karyawan",
                    enableSorting: false,
                    meta: { align: "right" },
                    cell: ({ getValue }) => formatNumber(getValue()),
                }),
                column.display({
                    id: "actions",
                    header: "Aksi",
                    cell: ({ row: { original: division } }) =>
                        mayEdit && (
                            <div className="flex gap-1">
                                <Button variant="ghost" onClick={() => setPanel({ kind: "form", division })}>
                                    Ubah
                                </Button>
                                {division.status === "active" && (
                                    <Button variant="ghost" onClick={() => setPanel({ kind: "deactivate", division })}>
                                        Nonaktifkan
                                    </Button>
                                )}
                            </div>
                        ),
                }),
            ]),
        [mayEdit],
    );
    const nextCursor = divisions.data?.next_cursor;
    const closePanel = () => setPanel(undefined);

    return (
        <section className="flex flex-col gap-4">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="text-2xl font-bold tracking-tight">Divisi</h1>
                {mayCreate && (
                    <Button onClick={() => setPanel({ kind: "form" })}>Tambah Divisi</Button>
                )}
            </div>
            <div role="group" aria-label="Status" className="flex gap-2">
                {STATUS_FILTERS.map((status) => (
                    <Button
                        key={status ?? "all"}
                        variant={search.status === status ? "default" : "outline"}
                        aria-pressed={search.status === status}
                        onClick={() => onSearch({ status, cursor: undefined })}
                    >
                        {status ? DIVISION_STATUS[status] : "Semua"}
                    </Button>
                ))}
            </div>
            <DataTable
                label="Divisi"
                columns={columns}
                rows={divisions.data?.items}
                getRowId={(row) => row.id}
                sort={search}
                onSort={(sort) => onSearch({ ...divisionSearch.parse(sort), status: search.status })}
                busy={divisions.isPlaceholderData}
                error={
                    divisions.error
                        ? { text: errorText(divisions.error), onRetry: () => void divisions.refetch() }
                        : undefined
                }
                empty={search.status ? DIVISION_TEXT.noMatch : mayCreate ? DIVISION_TEXT.empty : DIVISION_TEXT.emptyForReader}
            />
            {/* Keyset pages have no total and no page number (ADR 0004). */}
            <nav aria-label="Halaman" className="flex justify-end gap-2">
                <Button variant="outline" disabled={!search.cursor} onClick={() => onSearch({ cursor: undefined })}>
                    Halaman Pertama
                </Button>
                <Button
                    variant="outline"
                    disabled={!nextCursor || divisions.isPlaceholderData}
                    onClick={() => nextCursor && onSearch({ cursor: nextCursor })}
                >
                    Berikutnya
                </Button>
            </nav>
            {panel?.kind === "form" && (
                <DivisionForm context={context} division={panel.division} onClose={closePanel} />
            )}
            {panel?.kind === "deactivate" && (
                <DeactivateDialog context={context} division={panel.division} onClose={closePanel} />
            )}
        </section>
    );
}
