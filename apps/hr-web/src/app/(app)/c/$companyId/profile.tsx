import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { CompanyPage } from "#/features/company/components/company-page";
import { CompanySkeleton } from "#/features/company/components/company-skeleton";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { loadCompany } from "#/features/company/company.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/profile")({
    loader: ({ context, params: { companyId } }) => loadCompany(context.queryClient, company(companyId), companyId),
    head: ({ matches }) => pageHead(COMPANY_TEXT.profileTitle, matches),
    pendingComponent: CompanySkeleton,
    component: ProfilePage,
});

function ProfilePage() {
    const { companyId } = Route.useParams();
    const context = company(companyId);
    return (
        <OperationGate context={context} operation="GET /hr/company">
            <CompanyPage context={context} id={companyId} />
        </OperationGate>
    );
}
