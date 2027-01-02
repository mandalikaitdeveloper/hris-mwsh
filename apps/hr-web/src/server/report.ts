import type { components } from "@hris/api-client";

/** Named fields only (FD02). The API already made each label and each cell text. */
export const toPrint = ({ columns, rows, total, printed_at }: components["schemas"]["Print"]) => ({
    columns: columns.map(({ key, label }) => ({ key, label })),
    rows: rows.map((row) => row ?? []),
    total,
    printed_at,
});
export type PrintData = ReturnType<typeof toPrint>;

/** The file as bytes: a text would lose the mark of UTF-8 that Excel needs. No header of the API passes. */
export const csvFile = (bytes: ArrayBuffer) =>
    new Response(bytes, {
        headers: { "Content-Type": "text/csv; charset=utf-8", "Content-Disposition": "attachment" },
    });
