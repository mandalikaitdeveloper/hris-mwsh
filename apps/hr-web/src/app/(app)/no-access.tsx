import { createFileRoute } from "@tanstack/react-router";
import { START_TEXT } from "#/features/session/current-session.labels";
import { pageHead } from "#/lib/page-head";

/** The layout shows the card without a shell for this address. */
export const Route = createFileRoute("/(app)/no-access")({
    head: ({ matches }) => pageHead(START_TEXT.noAccessTitle, matches),
});
