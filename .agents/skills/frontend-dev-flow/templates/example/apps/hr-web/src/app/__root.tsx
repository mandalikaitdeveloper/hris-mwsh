import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, HeadContent, Outlet, Scripts } from "@tanstack/react-router";
import { Toaster } from "sonner";
import styles from "#/styles.css?url";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
    head: () => ({
        meta: [
            { charSet: "utf-8" },
            { name: "viewport", content: "width=device-width, initial-scale=1" },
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
                <Outlet />
                <Toaster />
                <Scripts />
            </body>
        </html>
    );
}
