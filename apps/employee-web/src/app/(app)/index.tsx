import { createFileRoute } from "@tanstack/react-router";
import { StartPage } from "#/features/session/components/start-page";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/")({
    head: ({ matches }) => pageHead("Beranda", matches),
    component: StartRoute,
});

function StartRoute() {
    const { session, tabs } = Route.useRouteContext();
    return <StartPage session={session} tabs={tabs} />;
}
