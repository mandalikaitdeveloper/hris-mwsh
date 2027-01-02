import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { GroupGate, OperationGate } from "#/components/layout/context-gate";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { PeoplePrint } from "#/features/account/components/people-print";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(print)/group/print/accounts")({
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches),
    component: PrintRoute,
});

function PrintRoute() {
    return (
        <GroupGate>
            <OperationGate context={group} operation="POST /hr/group/accounts/print">
                <PeoplePrint context={group} />
            </OperationGate>
        </GroupGate>
    );
}
