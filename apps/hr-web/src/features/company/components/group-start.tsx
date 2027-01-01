import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { group } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ArrowRight, Circle, CircleCheck, Pencil, RotateCw } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { canAny, entriesOf } from "#/components/layout/navigation";
import { useRights } from "#/components/layout/use-rights";
import { StartFrame } from "#/features/session/components/start-frame";
import { START_TEXT } from "#/features/session/current-session.labels";
import { companyQueries } from "../company.queries";
import { stepsOf } from "../company.setup";

// Loaded when it opens, so the first page of the Group stays small (FA16).
const GroupNameSheet = lazy(() => import("./group-name-sheet").then((part) => ({ default: part.GroupNameSheet })));

/** The four steps of the setup with their state. A step opens its screen, and hides that button without the right. */
export function GroupStart() {
    const setup = useQuery(companyQueries.setup());
    const { rights } = useRights(group);
    const [naming, setNaming] = useState(false);
    const mayName = rights !== undefined && can(rights, "PUT /hr/group/profile");
    const entries = entriesOf(group, rights);
    const steps = setup.data && stepsOf(setup.data);
    const next = steps?.find(({ done }) => !done);
    return (
        <StartFrame title={START_TEXT.groupTitle} hint={START_TEXT.groupHint}>
            {setup.error && (
                <Alert>
                    {errorText(setup.error)}
                    <Button variant="outline" onClick={() => void setup.refetch()}>
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            )}
            {!steps && !setup.error && <Skeleton className="h-72" />}
            {steps && (
                <ol className="flex flex-col divide-y divide-border rounded-md border border-border bg-card">
                    {steps.map((step, index) => {
                        const allowed = !step.needs || (rights !== undefined && canAny(rights, step.needs));
                        const entry = allowed ? entries.find(({ screen }) => screen === step.screen) : undefined;
                        const variant = step === next ? "default" : "outline"; // one primary button (DS-B01)
                        const Mark = step.done ? CircleCheck : Circle;
                        return (
                            <li key={step.title} className="flex flex-wrap items-center gap-4 p-4">
                                <span aria-hidden className="w-4 text-right font-mono text-body text-muted-foreground">
                                    {index + 1}
                                </span>
                                <div className="flex min-w-0 flex-1 flex-col gap-1">
                                    <h2 className="text-title font-bold">{step.title}</h2>
                                    <p className="flex items-center gap-2 text-body text-muted-foreground">
                                        <Mark
                                            aria-hidden
                                            className={step.done ? "size-4 shrink-0 text-success" : "size-4 shrink-0"}
                                        />
                                        <span data-testid="state" className="wrap-anywhere">
                                            {step.state}
                                        </span>
                                    </p>
                                </div>
                                {!step.screen && mayName && (
                                    <Button
                                        variant={variant}
                                        aria-label={`Ubah ${step.title}`}
                                        onClick={() => setNaming(true)}
                                    >
                                        <Pencil aria-hidden />
                                        Ubah
                                    </Button>
                                )}
                                {entry && (
                                    <Button asChild variant={variant}>
                                        <Link
                                            to={entry.to}
                                            search={step.company ? { company: step.company } : undefined}
                                            aria-label={`Buka ${step.title}`}
                                        >
                                            Buka
                                            <ArrowRight aria-hidden />
                                        </Link>
                                    </Button>
                                )}
                            </li>
                        );
                    })}
                </ol>
            )}
            <Suspense>{naming && <GroupNameSheet onClose={() => setNaming(false)} />}</Suspense>
        </StartFrame>
    );
}
