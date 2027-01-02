import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { Link } from "@tanstack/react-router";
import { FileUp, List } from "lucide-react";
import { type ReactNode, useId } from "react";
import { failureText, IMPORT_TEXT } from "../import.labels";
import { importCalls } from "../import.mode";
import { isRunning } from "../import.queries";
import { importLink, listLink } from "../import.route";
import { checkOf, rowsOfRun, wrongRowsOfRun } from "../import.rules";
import type { Import, ImportCompany } from "../import.server";
import { Counts } from "./counts";
import { DownloadButton } from "./download-button";
import { type Choice, ExistingChoice, StartButton } from "./start-import";
import { WrongRows } from "./wrong-rows";

type Props = Choice & {
    context: ActiveContext;
    data: Import;
    busy: boolean;
    problem?: ReactNode;
    onStart: () => void;
};

/** Step 3: what runs, what is done, and what failed, for each Company (AC21, AC23). */
export function ResultStep({ context, data, ...start }: Props) {
    const inGroup = context.kind === "group";
    const changed = data.companies.filter(({ failure }) => failure === "rows_changed");
    const waiting = data.companies.filter(({ status, failure }) => status === "previewed" && failure === "busy");
    const done = data.companies.some(({ status }) => status === "done");
    const calls = importCalls(context);
    return (
        <div className="flex flex-col gap-4">
            {data.companies.map((company) =>
                inGroup ? (
                    <CompanySection key={company.id} data={data} company={company} />
                ) : (
                    <Outcome key={company.id} data={data} company={company} heading="h2" />
                ),
            )}
            {changed.length > 0 && (
                <>
                    <WrongRows
                        rows={rowsOfRun(data, changed)}
                        total={changed.reduce((sum, one) => sum + wrongRowsOfRun(data, one), 0)}
                        inGroup={inGroup}
                    />
                    <div className="flex flex-col gap-1">
                        <DownloadButton
                            label={IMPORT_TEXT.download}
                            file="lokasi-diperbaiki.csv"
                            call={() => calls.rows(data.id)}
                        />
                        <p className="text-help text-muted-foreground">{IMPORT_TEXT.downloadHelp}</p>
                    </div>
                </>
            )}
            {waiting.length > 0 && <Retry context={context} data={data} waiting={waiting} {...start} />}
            {!isRunning(data) && (
                <div className="flex flex-wrap justify-end gap-2">
                    <Button asChild variant="outline">
                        <Link {...importLink(context)}>
                            <FileUp aria-hidden />
                            {IMPORT_TEXT.again}
                        </Link>
                    </Button>
                    {done && (
                        // One primary action: a Company that waits has it (DS-B01).
                        <Button asChild variant={waiting.length > 0 ? "outline" : "default"}>
                            <Link {...listLink(context)}>
                                <List aria-hidden />
                                {IMPORT_TEXT.seeList}
                            </Link>
                        </Button>
                    )}
                </div>
            )}
        </div>
    );
}

/** A Company that was busy can start again. The same call starts only the runs that are still a preview. */
function Retry({
    context,
    data,
    waiting,
    existing,
    onExisting,
    busy,
    problem,
    onStart,
}: Props & { waiting: ImportCompany[] }) {
    const { existing: matches, changes, locked } = checkOf({ ...data, companies: waiting }, existing);
    return (
        <div className="flex flex-col gap-3">
            {matches > 0 && <ExistingChoice existing={existing} onExisting={onExisting} />}
            {problem}
            {changes > 0 && (
                <div className="flex justify-end">
                    <StartButton
                        context={context}
                        companies={waiting}
                        rows={changes}
                        locked={locked}
                        busy={busy}
                        onStart={onStart}
                    />
                </div>
            )}
        </div>
    );
}

function CompanySection({ data, company }: { data: Import; company: ImportCompany }) {
    const id = useId();
    return (
        <section aria-labelledby={id} className="flex flex-col gap-2 rounded-md border border-border bg-card p-4">
            <h2 id={id} className="text-title font-bold wrap-anywhere">
                {company.name}
            </h2>
            <Outcome data={data} company={company} heading="h3" />
        </section>
    );
}

function Outcome({ data, company, heading: Heading }: { data: Import; company: ImportCompany; heading: "h2" | "h3" }) {
    const { status, failure, added, updated, unchanged, skipped } = company;
    if (status === "done")
        return (
            <div className="flex flex-col gap-3">
                <Heading className="text-title font-bold">{IMPORT_TEXT.done}</Heading>
                <Counts
                    label={IMPORT_TEXT.resultName}
                    items={[
                        [IMPORT_TEXT.added, added],
                        [IMPORT_TEXT.updated, updated],
                        [IMPORT_TEXT.unchanged, unchanged],
                        [IMPORT_TEXT.skipped, skipped],
                    ]}
                />
            </div>
        );
    if (status === "failed")
        return (
            <Alert>
                <div className="flex flex-col gap-1">
                    <p className="font-bold">{IMPORT_TEXT.failed}</p>
                    {failure && <p>{failureText(failure, wrongRowsOfRun(data, company))}</p>}
                </div>
            </Alert>
        );
    if (failure === "busy") return <Alert>{failureText(failure, 0)}</Alert>;
    return <Alert tone="info">{IMPORT_TEXT.running}</Alert>;
}
