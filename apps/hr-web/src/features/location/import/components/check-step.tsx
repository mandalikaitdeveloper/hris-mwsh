import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import type { ActiveContext } from "@hris/web-core/active-context";
import { formatNumber } from "@hris/web-core/format";
import { Link } from "@tanstack/react-router";
import { FileUp } from "lucide-react";
import type { ReactNode } from "react";
import { IMPORT_TEXT } from "../import.labels";
import { importCalls } from "../import.mode";
import { importLink } from "../import.route";
import { checkOf, reasonsOf } from "../import.rules";
import type { Import, ImportCompany } from "../import.server";
import { Counts } from "./counts";
import { DownloadButton } from "./download-button";
import { type Choice, ExistingChoice, StartButton } from "./start-import";
import { WrongRows } from "./wrong-rows";

type Props = Choice & {
    context: ActiveContext;
    data: Import;
    busy: boolean;
    /** Why the last start did not happen. */
    problem?: ReactNode;
    onStart: () => void;
};

/** Step 2: the counts, the choice, the wrong rows, and the one button that starts (AC21, AC23). */
export function CheckStep({ context, data, existing, onExisting, busy, problem, onStart }: Props) {
    const inGroup = context.kind === "group";
    const { new: added, existing: matches, changes, wrong, locked, updateOnly } = checkOf(data, existing);
    const nothing = !locked && changes === 0;
    const calls = importCalls(context);
    return (
        <div className="flex flex-col gap-4">
            <Counts
                label={IMPORT_TEXT.checkName}
                items={[
                    [IMPORT_TEXT.new, added],
                    [IMPORT_TEXT.existing, matches],
                    [IMPORT_TEXT.wrong, wrong],
                ]}
            />
            {inGroup && data.companies.length > 0 && <PerCompany companies={data.companies} existing={existing} />}
            {data.ignored_columns.length > 0 && (
                <Alert tone="info">{IMPORT_TEXT.ignored(data.ignored_columns.join(", "))}</Alert>
            )}
            {matches > 0 && <ExistingChoice existing={existing} onExisting={onExisting} />}
            {locked && (
                <Alert>
                    {updateOnly
                        ? IMPORT_TEXT.lockedUpdate(formatNumber(wrong))
                        : IMPORT_TEXT.locked(formatNumber(wrong))}
                </Alert>
            )}
            {problem}
            {nothing && <Alert tone="info">{IMPORT_TEXT.nothing}</Alert>}
            <WrongRows rows={reasonsOf(data.rejected_rows, existing)} total={wrong} inGroup={inGroup} />
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex flex-col gap-1">
                    {locked && (
                        <>
                            <DownloadButton
                                label={IMPORT_TEXT.download}
                                file="lokasi-diperbaiki.csv"
                                call={() => calls.rows(data.id)}
                            />
                            <p className="text-help text-muted-foreground">{IMPORT_TEXT.downloadHelp}</p>
                        </>
                    )}
                </div>
                <div className="flex flex-wrap justify-end gap-2">
                    <Button asChild variant="outline">
                        <Link {...importLink(context)}>
                            <FileUp aria-hidden />
                            {IMPORT_TEXT.replace}
                        </Link>
                    </Button>
                    {!nothing && (
                        <StartButton
                            context={context}
                            companies={data.companies}
                            rows={changes}
                            locked={locked}
                            busy={busy}
                            onStart={onStart}
                        />
                    )}
                </div>
            </div>
        </div>
    );
}

const column = columnHelper<ImportCompany & { salah: number }>();
const columns = column.columns([
    column.accessor("name", {
        header: IMPORT_TEXT.company,
        cell: ({ getValue }) => <span className="font-bold wrap-break-word">{getValue()}</span>,
    }),
    column.accessor("new", { header: IMPORT_TEXT.new }),
    column.accessor("existing", { header: IMPORT_TEXT.existing }),
    column.accessor("salah", { header: IMPORT_TEXT.wrong }),
]);

function PerCompany({ companies, existing }: { companies: ImportCompany[]; existing: Choice["existing"] }) {
    const rows = companies.map((one) => ({
        ...one,
        salah: one.wrong + (existing === "update" ? one.wrong_on_update : 0),
    }));
    return (
        <DataTable
            form="plain"
            label={IMPORT_TEXT.perCompany}
            columns={columns}
            rows={rows}
            getRowId={(row) => row.id}
        />
    );
}
