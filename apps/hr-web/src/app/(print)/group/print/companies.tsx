import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { GroupGate, OperationGate } from "#/components/layout/context-gate";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { CompanyPrint } from "#/features/company/components/company-print";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(print)/group/print/companies")({
    head: ({ matches }) => pageHead(COMPANY_TEXT.listTitle, matches),
    component: PrintRoute,
});

function PrintRoute() {
    return (
        <GroupGate>
            <OperationGate context={group} operation="POST /hr/group/companies/print">
                <CompanyPrint />
            </OperationGate>
        </GroupGate>
    );
}
