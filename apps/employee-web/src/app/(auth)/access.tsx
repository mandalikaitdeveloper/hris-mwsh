import { createFileRoute } from "@tanstack/react-router";
import { appLinksFn } from "#/features/access/access.functions";
import { ACCESS_TEXT } from "#/features/access/access.labels";
import { AccessPage } from "#/features/access/components/access-page";
import { pageHead } from "#/lib/page-head";

/** No session guard: a link also works in a browser that is signed in (AC44). */
export const Route = createFileRoute("/(auth)/access")({
    loader: () => appLinksFn(),
    // No second read of the addresses: after the first load the page sends only the save.
    staleTime: Number.POSITIVE_INFINITY,
    head: ({ matches }) => pageHead(ACCESS_TEXT.title, matches),
    component: AccessRoute,
});

function AccessRoute() {
    return <AccessPage links={Route.useLoaderData()} />;
}
