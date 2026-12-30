import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, HeadContent, Outlet, Scripts } from "@tanstack/react-router";
import { Toaster } from "sonner";
import { UpdateStrip } from "#/components/layout/update-strip";
import { appBuild } from "#/lib/app-build";
import styles from "#/styles.css?url";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
    head: () => ({
        meta: [
            { charSet: "utf-8" },
            { name: "viewport", content: "width=device-width, initial-scale=1" },
            { name: "app-build", content: appBuild() },
            { title: "HRIS" },
        ],
        links: [{ rel: "stylesheet", href: styles }],
    }),
    component: RootDocument,
});

function RootDocument() {
    return (
        <html lang="id">
            <head>
                <HeadContent />
            </head>
            <body className="bg-background text-foreground">
                <UpdateStrip />
                <Outlet />
                <Toaster />
                <Scripts />
            </body>
        </html>
    );
}
