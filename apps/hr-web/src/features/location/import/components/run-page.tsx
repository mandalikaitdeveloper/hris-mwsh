import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import type { ActiveContext } from "@hris/web-core/active-context";
import { AppError, errorText, isUncertain } from "@hris/web-core/app-error";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { FileUp, RotateCw } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { RouteError } from "#/components/layout/route-states";
import { companyQueries } from "#/features/company/company.queries";
import { useRefresh } from "#/features/session/use-refresh";
import { locationKeys } from "#/features/location/location.queries";
import { failureText, IMPORT_TEXT, importProblem } from "../import.labels";
import { importCalls } from "../import.mode";
import { importQueries } from "../import.queries";
import { importLink } from "../import.route";
import { stepOf } from "../import.rules";
import type { Existing } from "../import.schema";
import type { Import } from "../import.server";
import { CheckStep } from "./check-step";
import { ResultStep } from "./result-step";
import { WizardFrame } from "./wizard-frame";

type Props = { context: ActiveContext; importId: string };

/** The page of one import. The step comes from its status, so a reload goes on at the same place. */
export function RunPage({ context, importId }: Props) {
    const options = importQueries.status(context, importId);
    const read = useQuery(options);
    const client = useQueryClient();
    const [existing, setExisting] = useState<Existing>("skip");
    const start = useMutation({
        mutationFn: (choice: Existing) => importCalls(context).start(importId, choice),
        onSuccess: (data) => client.setQueryData(options.queryKey, data),
        // Also after a lost answer: the state of the import says what happened (DS-M07).
        onError: () => client.invalidateQueries({ queryKey: options.queryKey }),
    });
    useStaleLists(read.data);

    /**
     * Why the last start did not happen. A lost answer is never a failure: the page reads the state again, and says
     * "uncertain" only while a Company is still a preview (DS-M07).
     */
    function startProblem() {
        const companies = read.data?.companies ?? [];
        const lost = start.error !== null && isUncertain(start.error);
        if (start.error && !lost) return <Alert>{importProblem(start.error, context.kind)}</Alert>;
        if (step === 1 && companies.some(({ failure }) => failure === "busy"))
            return <Alert>{failureText("busy", 0)}</Alert>;
        if (lost && companies.some(({ status }) => status === "previewed"))
            return <Alert tone="info">{IMPORT_TEXT.uncertain}</Alert>;
    }

    const status = read.error instanceof AppError ? read.error.status : undefined;
    if (status === 403) return <RouteError error={read.error} />;
    const removed = status === 404;
    // A removed import has no step of its own: the wizard starts again.
    const step = removed ? 0 : read.data && stepOf(read.data) === "result" ? 2 : 1;
    const problem = startProblem();
    const shared = {
        context,
        existing,
        onExisting: setExisting,
        busy: start.isPending,
        problem,
        onStart: () => start.mutate(existing),
    };
    return (
        <WizardFrame context={context} step={step}>
            {removed ? (
                <Removed context={context} />
            ) : (
                <>
                    {read.error && (
                        <Alert>
                            {errorText(read.error)}
                            <Button variant="outline" onClick={() => void read.refetch()}>
                                <RotateCw aria-hidden />
                                {IMPORT_TEXT.retry}
                            </Button>
                        </Alert>
                    )}
                    {!read.data && !read.error && <Skeleton className="h-40 w-full" />}
                    {read.data &&
                        (step === 1 ? (
                            <CheckStep data={read.data} {...shared} />
                        ) : (
                            <ResultStep data={read.data} {...shared} />
                        ))}
                </>
            )}
        </WizardFrame>
    );
}

function Removed({ context }: { context: ActiveContext }) {
    return (
        <Alert tone="info">
            {IMPORT_TEXT.removed}
            <Button asChild variant="outline">
                <Link {...importLink(context)}>
                    <FileUp aria-hidden />
                    {IMPORT_TEXT.again}
                </Link>
            </Button>
        </Alert>
    );
}

/** Once per ended run, the lists of its Company are stale, here and in the other tabs (FD10). */
function useStaleLists(data: Import | undefined) {
    const refresh = useRefresh();
    const told = useRef("");
    const ended =
        data?.companies
            .filter(({ status }) => status === "done" || status === "failed")
            .map(({ id }) => id)
            .join(",") ?? "";
    useEffect(() => {
        if (!ended || told.current === ended) return;
        told.current = ended;
        refresh(...ended.split(",").flatMap(locationKeys), companyQueries.setup().queryKey);
    }, [ended, refresh]);
}
