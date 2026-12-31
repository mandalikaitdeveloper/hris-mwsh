import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { PositionsPage } from "#/features/organization/components/positions-page";
import { POSITION_TEXT } from "#/features/organization/organization.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/positions")({
    loader: ({ context }) => startQuery(context.queryClient, organizationQueries.positions()),
    head: ({ matches }) => pageHead(POSITION_TEXT.title, matches),
    component: () => (
        <OperationGate context={group} operation="GET /hr/group/positions">
            <PositionsPage />
        </OperationGate>
    ),
});
