import { columnHelper, DataTable } from "@hris/ui/data-table";
import { useMemo } from "react";
import { IMPORT_TEXT } from "../import.labels";
import type { WrongRow } from "../import.server";

const SHOWN = 100;
type Row = WrongRow & { key: string };
const column = columnHelper<Row>();

/** The text of a cell of the file is data: React shows it as text, never as a link or as HTML. */
const columnsOf = (inGroup: boolean) =>
    column.columns([
        column.accessor("line", { header: IMPORT_TEXT.line }),
        ...(inGroup
            ? [
                  column.accessor("company_code", {
                      header: IMPORT_TEXT.company,
                      cell: ({ getValue }) => getValue() ?? "—",
                  }),
              ]
            : []),
        column.accessor("column", { header: IMPORT_TEXT.rowColumn, cell: ({ getValue }) => getValue() ?? "—" }),
        column.accessor("message", {
            header: IMPORT_TEXT.reason,
            cell: ({ getValue }) => <span className="block min-w-48 wrap-break-word">{getValue()}</span>,
        }),
    ]);

/** `total` is the number of wrong rows of the file, which can be above the number of reasons that arrived. */
export function WrongRows({ rows, total, inGroup }: { rows: WrongRow[]; total: number; inGroup: boolean }) {
    const columns = useMemo(() => columnsOf(inGroup), [inGroup]);
    const shown = useMemo(() => rows.slice(0, SHOWN).map((row, at) => ({ ...row, key: String(at) })), [rows]);
    // Rows that the answer did not hold still count, so the sentence about the download stays (ui.md → Wrong rows).
    if (shown.length === 0 && total === 0) return null;
    const more = rows.length > SHOWN || total > new Set(shown.map(({ line }) => line)).size;
    return (
        <section className="flex flex-col gap-2">
            <h3 className="text-body font-bold">{IMPORT_TEXT.wrongRows}</h3>
            {shown.length > 0 && (
                <DataTable
                    form="plain"
                    label={IMPORT_TEXT.wrongRows}
                    columns={columns}
                    rows={shown}
                    getRowId={(row) => row.key}
                />
            )}
            {more && <p className="text-help text-muted-foreground">{IMPORT_TEXT.firstRows}</p>}
        </section>
    );
}
