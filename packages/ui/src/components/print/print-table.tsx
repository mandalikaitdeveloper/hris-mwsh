type Props = {
    columns: { key: string; label: string }[];
    /** One text per column, in the order of `columns`. They never change after the first render. */
    rows: string[][];
};

const cell = "border border-foreground/50 px-2 py-1.5 text-left align-top wrap-anywhere";

/** The table of a printed list (DS-P01). It has no scroll box: the browser cuts it into pages and repeats its header. */
export function PrintTable({ columns, rows }: Props) {
    return (
        <table className="w-full border-collapse">
            <thead>
                <tr className="bg-muted">
                    {columns.map(({ key, label }) => (
                        <th key={key} scope="col" className={`${cell} font-bold`}>
                            {label}
                        </th>
                    ))}
                </tr>
            </thead>
            <tbody>
                {rows.map((row, index) => (
                    // reason: a printed row has no id, and the rows keep their order (FT08).
                    <tr key={index} className="break-inside-avoid even:bg-muted/50">
                        {columns.map(({ key }, at) => (
                            <td key={key} className={cell}>
                                {row[at] || "—"}
                            </td>
                        ))}
                    </tr>
                ))}
            </tbody>
        </table>
    );
}
