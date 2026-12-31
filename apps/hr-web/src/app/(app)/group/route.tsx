import { createFileRoute, Outlet } from "@tanstack/react-router";
import { GroupGate } from "#/components/layout/context-gate";

/** Every page of the Group mode needs a Group role. Each page also checks its own operation. */
export const Route = createFileRoute("/(app)/group")({
    component: GroupLayout,
});

function GroupLayout() {
    return (
        <GroupGate>
            <Outlet />
        </GroupGate>
    );
}
