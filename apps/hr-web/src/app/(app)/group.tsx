import { createFileRoute } from "@tanstack/react-router";
import { GroupGate } from "#/components/layout/context-gate";
import { StartPage } from "#/features/session/components/start-page";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group")({
    head: ({ matches }) => pageHead(SHELL_TEXT.home, matches),
    component: GroupStart,
});

function GroupStart() {
    return (
        <GroupGate>
            <StartPage mode="group" />
        </GroupGate>
    );
}
