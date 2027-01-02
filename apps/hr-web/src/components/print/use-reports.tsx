import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { formatNumber } from "@hris/web-core/format";
import { useMutation } from "@tanstack/react-query";
import { Download, Printer } from "lucide-react";
import { type MouseEvent, useEffect, useState } from "react";
import { offerPrint } from "./print-channel";
import { REPORT_TEXT, REPORT_ZONE, reportProblem } from "./report.labels";

type Options<R extends object> = {
    /** The name of the file, without the date. */
    file: string;
    /** The address of the print page. */
    path: string;
    total: number | undefined;
    selected: string[];
    /** The filters, the sort, and the selection of the screen, with these columns. */
    request: (columns: string[]) => R;
    makeCsv: (request: R) => Promise<Response>;
};
type Problem = { at: string; tone: "error" | "info"; text: string };

/** "CSV" and "Cetak" of a list (DS-B02), and the message of a report that did not come. */
export function useReports<R extends object>({ file, path, total, selected, request, makeCsv }: Options<R>) {
    const at = JSON.stringify(request([]));
    const [problem, setProblem] = useState<Problem>();
    const csv = useMutation({
        mutationFn: async (body: R) => save(await (await makeCsv(body)).blob(), file),
        onError: (cause) => setProblem({ at, tone: "error", text: reportProblem(cause) }),
    });
    const [offers] = useState(() => new Set<() => void>());
    useEffect(
        () => () => {
            for (const close of offers) close();
            offers.clear();
        },
        [offers],
    );
    const isEmpty = (text: string) => {
        setProblem(total === 0 ? { at, tone: "info", text } : undefined);
        return total === 0;
    };
    // The default action of the click opens the tab, so no pop-up blocker stops it. The address changes just before.
    const print = (event: MouseEvent<HTMLAnchorElement>, columns: string[]) => {
        if (isEmpty(REPORT_TEXT.noPrint)) return event.preventDefault();
        const { name, close } = offerPrint(request(columns));
        offers.add(close);
        event.currentTarget.hash = name;
    };
    const count = selected.length > 0 ? ` (${formatNumber(selected.length)})` : "";
    return {
        buttons: (columns: string[]) => (
            <>
                <Button
                    variant="outline"
                    size="sm"
                    disabled={csv.isPending}
                    onClick={() => !isEmpty(REPORT_TEXT.noFile) && csv.mutate(request(columns))}
                >
                    <Download aria-hidden />
                    CSV{count}
                </Button>
                <Button asChild variant="outline" size="sm">
                    <a
                        href={path}
                        target="_blank"
                        rel="noopener"
                        onClick={(event) => print(event, columns)}
                        onAuxClick={(event) => event.button === 1 && print(event, columns)}
                    >
                        <Printer aria-hidden />
                        Cetak{count}
                    </a>
                </Button>
            </>
        ),
        // Another filter or selection is the answer of the person to the message, so it goes away.
        problem: problem?.at === at && <Alert tone={problem.tone}>{problem.text}</Alert>,
    };
}

/** The name holds the day and no person: the file may land in a shared folder. */
function save(blob: Blob, file: string) {
    const day = new Intl.DateTimeFormat("en-CA", { timeZone: REPORT_ZONE }).format(new Date());
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `${file}-${day}.csv`;
    link.click();
    URL.revokeObjectURL(url);
}
