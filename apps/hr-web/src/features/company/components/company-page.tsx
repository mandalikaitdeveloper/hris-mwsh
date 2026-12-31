import { Skeleton } from "@hris/ui/skeleton";
import type { ActiveContext } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { lazy, Suspense, useState } from "react";
import { RouteError } from "#/components/layout/route-states";
import { useRights } from "#/components/layout/use-rights";
import { companyQueries } from "../company.queries";
import type { CompanyRecord } from "../company.server";
import { CompanyEditor } from "./company-editor";
import { CompanyFacts } from "./company-facts";
import { CompanyFrame } from "./company-frame";

// Loaded when it opens, so the page stays small (FA16).
const CompanyStatusDialog = lazy(() =>
    import("./company-status-dialog").then((part) => ({ default: part.CompanyStatusDialog })),
);

type Props = { context: ActiveContext; id: string };

/** One Company: the detail of the Group mode, and the own profile of the Company mode. */
export function CompanyPage({ context, id }: Props) {
    const company = useQuery(companyQueries.detail(context, id));
    if (company.data) return <CompanyView key={id} context={context} read={company.data} />;
    return company.error ? <RouteError error={company.error} /> : <CompanySkeleton />;
}

const ALL_FIELDS = ["code", "name", "address", "phone", "email"] as const;

function CompanyView({ context, read }: { context: ActiveContext; read: CompanyRecord }) {
    const inGroup = context.kind === "group";
    const { rights } = useRights(context);
    const mayWrite =
        rights !== undefined && can(rights, inGroup ? "PATCH /hr/group/companies/{company_id}" : "PATCH /hr/company");
    const [opened, setBase] = useState(read);
    // A logo keeps the version, so the newest one shows beside an open draft too.
    const base = { ...opened, logo_url: read.logo_url };
    const [changingStatus, setChangingStatus] = useState(false);
    // An inactive Company refuses each change except its activation (BR5).
    const editing = mayWrite && base.status === "active";
    const watched = useQuery({
        ...companyQueries.watch(context, base.id),
        enabled: editing,
        initialData: read, // the page read it just now
    });
    const latest = watched.data.version > read.version ? watched.data : read;
    const newer = latest.version > base.version ? latest : undefined;
    // Only a form can hold a draft. A text takes the newest record by itself (FD11).
    if (newer && !editing) setBase(newer);

    const mayChangeStatus =
        inGroup &&
        rights !== undefined &&
        can(
            rights,
            base.status === "active"
                ? "POST /hr/group/companies/{company_id}/deactivate"
                : "POST /hr/group/companies/{company_id}/activate",
        );
    const onStatus = mayChangeStatus ? () => setChangingStatus(true) : undefined;
    return (
        <>
            {editing ? (
                <CompanyEditor context={context} base={base} newer={newer} onBase={setBase} onStatus={onStatus} />
            ) : (
                <CompanyFrame company={base} inGroup={inGroup} onStatus={onStatus}>
                    <div className="rounded-md border border-border bg-card p-4">
                        <CompanyFacts company={base} names={ALL_FIELDS} />
                    </div>
                </CompanyFrame>
            )}
            <Suspense>
                {changingStatus && (
                    <CompanyStatusDialog company={base} onClose={() => setChangingStatus(false)} onChanged={setBase} />
                )}
            </Suspense>
        </>
    );
}

/** The shape of the page while its record loads (DS-M04). */
export function CompanySkeleton() {
    return (
        <div className="flex w-full flex-col gap-5">
            <Skeleton className="h-10 w-72 max-w-full" />
            <Skeleton className="h-96" />
        </div>
    );
}
