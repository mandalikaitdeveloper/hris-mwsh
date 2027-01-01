import { createFileRoute, redirect } from "@tanstack/react-router";
import { liveSessionFn } from "#/features/session/sign-in.functions";

/** The pages before a session. Each one brings its own brand frame, because each one has its own title. */
export const Route = createFileRoute("/(auth)")({
    // A live session opens the start page instead (AC42). A dead cookie goes away and the page stays (AC35).
    beforeLoad: async () => {
        if (await liveSessionFn()) throw redirect({ to: "/" });
    },
});
