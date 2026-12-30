import { createFileRoute, redirect } from "@tanstack/react-router";
import { sessionQueries } from "#/features/session/session.queries";

/** Opens the first Company of the person. A real app shows a chooser when there are several. */
export const Route = createFileRoute("/")({
    beforeLoad: async ({ context }) => {
        const session = await context.queryClient.query(sessionQueries.current());
        const first = session?.companies[0];
        if (!first) throw redirect({ to: "/login" });
        throw redirect({ to: "/c/$companyId/divisions", params: { companyId: first.id } });
    },
});
