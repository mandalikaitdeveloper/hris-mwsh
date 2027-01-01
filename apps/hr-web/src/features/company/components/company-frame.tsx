import { Button } from "@hris/ui/button";
import { StatusBadge } from "@hris/ui/status-badge";
import { Link } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { PageTitle } from "#/components/layout/page-title";
import { COMPANY_STATUS, STATUS_TONE } from "../company.labels";
import type { CompanyRecord } from "../company.server";
import { CompanyLogo } from "./company-logo";
import { statusAction } from "./status-action";

type Props = {
    company: CompanyRecord;
    /** Only the detail of the Group mode has a list to go back to. */
    inGroup: boolean;
    /** Opens the status dialog. Undefined without the right. */
    onStatus?: () => void;
    children: ReactNode;
};

/**
 * The object page of a Company, for reading and for editing (DS-F03). The content scrolls below the header, so the header
 * stays visible without a layer of its own (DS-E03).
 */
export function CompanyFrame({ company, inGroup, onStatus, children }: Props) {
    const action = statusAction(company);
    return (
        <div className="flex h-full w-full flex-col gap-5">
            <header className="flex shrink-0 flex-col items-start gap-2">
                {inGroup && (
                    <Button asChild variant="ghost" size="sm" className="-ml-3">
                        <Link to="/group/companies">
                            <ArrowLeft aria-hidden />
                            Kembali
                        </Link>
                    </Button>
                )}
                <div className="flex w-full flex-wrap items-center justify-between gap-4">
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                        <CompanyLogo name={company.name} url={company.logo_url} />
                        <PageTitle
                            title={company.name}
                            badge={
                                <>
                                    <StatusBadge tone={STATUS_TONE[company.status]}>
                                        {COMPANY_STATUS[company.status]}
                                    </StatusBadge>
                                    {inGroup && <ContextBadge />}
                                </>
                            }
                        />
                    </div>
                    {onStatus && (
                        <Button variant={action.variant} onClick={onStatus}>
                            <action.icon aria-hidden />
                            {action.verb}
                        </Button>
                    )}
                </div>
            </header>
            {/* The padding keeps a focus ring inside the scroll box. */}
            <div className="-m-1 min-h-0 flex-1 overflow-y-auto p-1">{children}</div>
        </div>
    );
}
