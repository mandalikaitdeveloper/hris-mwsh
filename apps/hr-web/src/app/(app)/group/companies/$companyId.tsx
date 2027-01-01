import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { CompanyPage } from "#/features/company/components/company-page";
import { CompanySkeleton } from "#/features/company/components/company-skeleton";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { loadCompany } from "#/features/company/company.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/companies/$companyId")({
    loader: ({ context, params }) => loadCompany(context.queryClient, group, params.companyId),
    head: ({ matches }) => pageHead(COMPANY_TEXT.listTitle, matches),
    pendingComponent: CompanySkeleton,
    component: CompanyDetailPage,
});

function CompanyDetailPage() {
    const { companyId } = Route.useParams();
    return (
        <OperationGate context={group} operation="GET /hr/group/companies/{company_id}">
            <CompanyPage context={group} id={companyId} />
        </OperationGate>
    );
}
