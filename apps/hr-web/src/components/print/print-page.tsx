import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { formatDateTime, formatNumber } from "@hris/web-core/format";
import { useMutation } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { Printer, RotateCw } from "lucide-react";
import { type ReactNode, useEffect, useEffectEvent, useState } from "react";
import type { z } from "zod";
import { useSession } from "#/components/layout/session-context";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import type { PrintData } from "#/server/report";
import { askPrint } from "./print-channel";
import { REPORT_TEXT, REPORT_ZONE, reportProblem } from "./report.labels";

const WAIT_MS = 5_000;

/** The rows of the API, and the filter in words. */
export type Report = PrintData & { filters: string[] };
type Props<R> = { title: string; schema: z.ZodType<R>; print: (request: R) => Promise<Report> };

/** The tab of a printed list. It asks the list for the request, reads the rows, and opens the print dialog once. */
export function PrintPage<R>({ title, schema, print }: Props<R>) {
    const [gone, setGone] = useState(false);
    // A mutation: each call counts as a report and writes an audit entry, so nothing may repeat it by itself.
    const report = useMutation({ mutationFn: (request: R) => print(request) });
    const start = useEffectEvent((answer: unknown) => {
        const request = schema.safeParse(answer);
        if (request.success) report.mutate(request.data);
        return request.success;
    });
    useEffect(() => {
        let close = () => {};
        const timer = setTimeout(() => {
            close();
            setGone(true);
        }, WAIT_MS);
        const stop = () => {
            clearTimeout(timer);
            close();
        };
        const name = window.location.hash.slice(1);
        if (name) close = askPrint(name, (answer) => start(answer) && stop());
        return stop;
    }, []);
    const { data, error } = report;
    useEffect(() => {
        if (!data?.rows.length) return;
        let here = true;
        void document.fonts.ready.then(() => here && window.print());
        return () => {
            here = false;
        };
    }, [data]);

    if (error)
        return (
            <Message>
                <Alert>
                    {reportProblem(error)}
                    <Button
                        variant="outline"
                        onClick={() => report.variables !== undefined && report.mutate(report.variables)}
                    >
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            </Message>
        );
    if (gone)
        return (
            <Message>
                <Alert>{REPORT_TEXT.gone}</Alert>
            </Message>
        );
    if (!data)
        return (
            <Message>
                <p role="status">{REPORT_TEXT.preparing}</p>
            </Message>
        );
    if (data.rows.length === 0)
        return (
            <Message>
                <Alert tone="info">{REPORT_TEXT.noPrint}</Alert>
            </Message>
        );
    return <PrintSheet title={title} report={data} />;
}

const Message = ({ children }: { children: ReactNode }) => <main className="p-6 text-body">{children}</main>;

const cell = "border border-foreground/50 px-2 py-1.5 text-left align-top wrap-anywhere";

function PrintSheet({ title, report }: { title: string; report: Report }) {
    const session = useSession();
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const company = session.companies.find(({ id }) => id === companyId);
    const { columns, rows, total, printed_at, filters } = report;
    return (
        <main className="print-sheet mx-auto flex max-w-5xl flex-col gap-4 bg-card p-6 text-xs text-foreground print:max-w-none print:p-0">
            <header className="flex items-start justify-between gap-6">
                <div className="flex flex-col gap-1">
                    <p className="text-body font-bold">{company?.name ?? session.group_name ?? SHELL_TEXT.group}</p>
                    <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
                    <p>{filters.length > 0 ? filters.join(" · ") : REPORT_TEXT.everything}</p>
                </div>
                <div className="flex flex-col items-end gap-1 text-right">
                    <p>{REPORT_TEXT.printed(formatDateTime(printed_at, REPORT_ZONE), session.name)}</p>
                    <p>{formatNumber(total)} baris</p>
                    <Button className="mt-1 print:hidden" onClick={() => window.print()}>
                        <Printer aria-hidden />
                        Cetak
                    </Button>
                </div>
            </header>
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
                        // The rows never change, and a text can repeat.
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
        </main>
    );
}
