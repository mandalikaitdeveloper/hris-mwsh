import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { CompanyGate, OperationGate } from "#/components/layout/context-gate";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { PeoplePrint } from "#/features/account/components/people-print";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(print)/c/$companyId/print/accounts")({
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches),
    component: PrintRoute,
});

function PrintRoute() {
    const { companyId } = Route.useParams();
    const context = company(companyId);
    return (
        <CompanyGate companyId={companyId}>
            <OperationGate context={context} operation="POST /hr/accounts/print">
                <PeoplePrint context={context} />
            </OperationGate>
        </CompanyGate>
    );
}
