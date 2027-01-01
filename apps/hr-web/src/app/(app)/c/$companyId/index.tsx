import { createFileRoute } from "@tanstack/react-router";
import { StartPage } from "#/features/session/components/start-page";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/")({
    head: ({ matches }) => pageHead(SHELL_TEXT.home, matches),
    component: () => <StartPage mode="company" />,
});
