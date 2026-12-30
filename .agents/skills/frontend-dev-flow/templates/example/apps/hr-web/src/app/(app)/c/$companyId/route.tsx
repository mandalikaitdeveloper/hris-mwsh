import { createFileRoute, notFound, Outlet } from "@tanstack/react-router";
import { z } from "zod";

/** Checks the shape only. The API answers 404 for a Company of somebody else (ADR 0008). */
export const Route = createFileRoute("/(app)/c/$companyId")({
    beforeLoad: ({ params }) => {
        if (!z.uuid().safeParse(params.companyId).success) throw notFound();
    },
    component: Outlet,
});
