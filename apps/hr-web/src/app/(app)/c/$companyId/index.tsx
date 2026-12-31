import { createFileRoute } from "@tanstack/react-router";
import { CompanyGate } from "#/components/layout/context-gate";
import { StartPage } from "#/features/session/components/start-page";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/")({
    head: ({ matches }) => pageHead(SHELL_TEXT.home, matches),
    component: CompanyStart,
});

function CompanyStart() {
    const { companyId } = Route.useParams();
    return (
        <CompanyGate companyId={companyId}>
            <StartPage mode="company" />
        </CompanyGate>
    );
}
