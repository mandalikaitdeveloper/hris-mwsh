import { createFileRoute } from "@tanstack/react-router";
import { startFn } from "#/features/session/start.functions";
import { startRedirect } from "#/features/session/start.route";

/** `/` only chooses the context and goes there (BR34). */
export const Route = createFileRoute("/")({
    beforeLoad: async () => {
        throw startRedirect(await startFn());
    },
});
