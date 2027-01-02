import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { StatusBadge } from "@hris/ui/status-badge";
import { errorText } from "@hris/web-core/app-error";
import { useQuery } from "@tanstack/react-query";
import { RotateCw } from "lucide-react";
import { type ReactNode, useEffect, useRef } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { PageTitle } from "#/components/layout/page-title";
import { organizationQueries } from "#/features/organization/organization.queries";
import { LOCATION_STATUS, LOCATION_TEXT, STATUS_TONE } from "../location.labels";
import type { Place } from "../location.mode";
import type { LocationRecord } from "../location.server";

type Props = {
    place: Place;
    record?: LocationRecord;
    back?: ReactNode;
    actions?: ReactNode;
    /** The focus goes to the title when the page appears. */
    focusTitle?: boolean;
    children: ReactNode;
};

/** The head stays visible, because the content scrolls below it (DS-F03, DS-E03). */
export function LocationFrame({ place, record, back, actions, focusTitle, children }: Props) {
    const title = useRef<HTMLHeadingElement>(null);
    // After the task in which a closing dialog gives the focus back to its button, which is gone with the form.
    useEffect(() => {
        if (!focusTitle) return;
        const later = setTimeout(() => title.current?.focus());
        return () => clearTimeout(later);
    }, [focusTitle]);
    // The Group mode prepares another Company, so the head names it (DS-HR05).
    const inGroup = place.mode === "group";
    const company = useQuery({ ...organizationQueries.company(place.companyId), enabled: inGroup });
    return (
        <div className="flex h-full w-full flex-col gap-5">
            <header className="flex shrink-0 flex-col items-start gap-2">
                {back}
                <div className="flex w-full flex-wrap items-center justify-between gap-4">
                    <PageTitle
                        titleRef={title}
                        title={record?.name ?? LOCATION_TEXT.add}
                        // The space holds the line while the name loads, so nothing jumps.
                        hint={inGroup && (company.data?.[0]?.label ?? "\u00a0")}
                        badge={
                            <>
                                {record && (
                                    <StatusBadge tone={STATUS_TONE[record.status]}>
                                        {LOCATION_STATUS[record.status]}
                                    </StatusBadge>
                                )}
                                {place.mode === "group" && <ContextBadge />}
                            </>
                        }
                    />
                    {actions}
                </div>
                {company.error && (
                    <Alert>
                        {errorText(company.error)}
                        <Button variant="outline" onClick={() => void company.refetch()}>
                            <RotateCw aria-hidden />
                            Coba Lagi
                        </Button>
                    </Alert>
                )}
            </header>
            {children}
        </div>
    );
}

/** The box that scrolls below the head, and above the footer of a form. */
export function LocationScrollBox({ record, children }: { record?: LocationRecord; children: ReactNode }) {
    return (
        // The padding keeps a focus ring inside the scroll box. The id belongs to this record: without one the router
        // keys the box by its place, and the page of the next record would open at the same position.
        <div
            data-scroll-restoration-id={`location-${record?.id ?? "new"}`}
            className="-m-1 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-1"
        >
            {children}
        </div>
    );
}
