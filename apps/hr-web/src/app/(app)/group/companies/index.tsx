import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { CompanyList } from "#/features/company/components/company-list";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { companyQueries } from "#/features/company/company.queries";
import { companySearch, toQuery } from "#/features/company/company.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/companies/")({
    validateSearch: companySearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, deps }) => startQuery(context.queryClient, companyQueries.list(group, toQuery(deps))),
    head: ({ matches }) => pageHead(COMPANY_TEXT.listTitle, matches),
    component: CompaniesPage,
});

function CompaniesPage() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={group} operation="GET /hr/group/companies">
            <CompanyList
                search={search}
                onSearch={(next) => void navigate({ search: (prev) => ({ ...prev, ...next }), resetScroll: false })}
            />
        </OperationGate>
    );
}
