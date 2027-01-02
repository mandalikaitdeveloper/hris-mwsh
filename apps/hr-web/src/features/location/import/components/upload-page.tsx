import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import { FileDropZone } from "@hris/ui/file-drop-zone";
import type { ActiveContext } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { useMutation, useQuery } from "@tanstack/react-query";
import { FileSearch, LoaderCircle, RotateCw } from "lucide-react";
import { useState } from "react";
import { useSession } from "#/components/layout/session-context";
import { IMPORT_TEXT, importProblem, TOO_LARGE } from "../import.labels";
import { importCalls } from "../import.mode";
import { importQueries } from "../import.queries";
import { IMPORT_MAX_BYTES } from "../import.schema";
import type { ImportColumn } from "../import.server";
import { DownloadButton } from "./download-button";
import { WizardFrame } from "./wizard-frame";

type Props = { context: ActiveContext; onUploaded: (importId: string) => void };

/** Step 1: the template, what the file holds, and the file (ui.md → Import). */
export function UploadPage({ context, onUploaded }: Props) {
    const inGroup = context.kind === "group";
    const { companies } = useSession();
    const name = companies.find((one) => context.kind === "company" && one.id === context.companyId)?.name ?? "";
    const calls = importCalls(context);
    return (
        <WizardFrame
            context={context}
            step={0}
            hint={inGroup ? `${IMPORT_TEXT.hint} ${IMPORT_TEXT.hintGroup}` : IMPORT_TEXT.hint}
        >
            <section className="flex flex-col gap-3 rounded-md border border-border bg-card p-4">
                <p className="text-body">{inGroup ? IMPORT_TEXT.templateGroup : IMPORT_TEXT.templateFor(name)}</p>
                <ul className="text-body text-muted-foreground">
                    <li>{IMPORT_TEXT.limits}</li>
                    <li>{IMPORT_TEXT.excel}</li>
                </ul>
                <DownloadButton label={IMPORT_TEXT.template} file="template-lokasi.csv" call={calls.template} />
            </section>
            <FileForm context={context} onUploaded={onUploaded} />
            <Columns context={context} />
        </WizardFrame>
    );
}

function FileForm({ context, onUploaded }: Props) {
    const [file, setFile] = useState<File | null>(null);
    const upload = useMutation({ mutationFn: (chosen: File) => importCalls(context).upload(chosen) });
    const busy = upload.isPending || upload.isSuccess;
    return (
        <section className="flex flex-col gap-3 rounded-md border border-border bg-card p-4">
            <FileDropZone
                label={IMPORT_TEXT.fileLabel}
                accept=".csv,text/csv"
                maxBytes={IMPORT_MAX_BYTES}
                file={file}
                onFileChange={(next) => {
                    upload.reset(); // the reason of the file before
                    setFile(next);
                }}
                messages={{
                    kind: "Berkas ini bukan CSV. Di Excel, simpan sebagai CSV UTF-8.",
                    tooLarge: TOO_LARGE,
                }}
                error={upload.error ? importProblem(upload.error, context.kind) : undefined}
                busy={upload.isPending}
            />
            <Button
                className="self-start"
                disabled={!file || busy}
                // A callback of one call is skipped after the page closed, so a late answer moves nobody (DS-O05).
                onClick={() => file && upload.mutate(file, { onSuccess: ({ id }) => onUploaded(id) })}
            >
                {upload.isPending ? (
                    <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                ) : (
                    <FileSearch aria-hidden />
                )}
                {upload.isPending ? IMPORT_TEXT.checking : IMPORT_TEXT.check}
            </Button>
        </section>
    );
}

const column = columnHelper<ImportColumn>();
const columns = column.columns([
    column.accessor("name", {
        header: IMPORT_TEXT.column,
        cell: ({ getValue }) => <span className="font-bold whitespace-nowrap">{getValue()}</span>,
    }),
    column.accessor("required", {
        header: IMPORT_TEXT.required,
        cell: ({ getValue }) => (getValue() ? IMPORT_TEXT.yes : IMPORT_TEXT.no),
    }),
    column.accessor("example", { header: IMPORT_TEXT.example }),
    column.accessor("help", {
        header: IMPORT_TEXT.help,
        // A width of its own: on a phone the table scrolls, and no word breaks in the middle.
        cell: ({ getValue }) => <span className="block min-w-52">{getValue()}</span>,
    }),
]);

function Columns({ context }: { context: ActiveContext }) {
    const read = useQuery(importQueries.columns(context));
    return (
        <section className="flex flex-col gap-2">
            <h2 className="text-title font-bold">{IMPORT_TEXT.columns}</h2>
            {read.error && (
                <Alert>
                    {errorText(read.error)}
                    <Button variant="outline" onClick={() => void read.refetch()}>
                        <RotateCw aria-hidden />
                        {IMPORT_TEXT.retry}
                    </Button>
                </Alert>
            )}
            {read.data && (
                <DataTable
                    form="plain"
                    label={IMPORT_TEXT.columns}
                    columns={columns}
                    rows={read.data}
                    getRowId={(row) => row.name}
                />
            )}
        </section>
    );
}
