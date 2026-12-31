import { createFileRoute, getRouteApi } from "@tanstack/react-router";
import { StartPage } from "#/features/session/components/start-page";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/")({
    head: ({ matches }) => pageHead("Beranda", matches),
    component: StartRoute,
});

const root = getRouteApi("__root__");

function StartRoute() {
    const { session, tabs } = Route.useRouteContext();
    const { name } = root.useLoaderData();
    return <StartPage session={session} appName={name} tabs={tabs} />;
}
