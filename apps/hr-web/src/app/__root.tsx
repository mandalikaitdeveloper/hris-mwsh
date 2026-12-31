import bodyFont from "@hris/ui/body-font";
import { Toaster } from "@hris/ui/toaster";
import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, HeadContent, Outlet, Scripts } from "@tanstack/react-router";
import { AppName } from "#/components/layout/frame";
import { UpdateStrip } from "#/components/layout/update-strip";
import type { PageSession } from "#/components/layout/page-session";
import { appBuild } from "#/lib/app-build";
import { appInfoFn } from "#/lib/app-info";
import styles from "#/styles.css?url";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient; pageSession: PageSession }>()({
    loader: () => appInfoFn(),
    staleTime: Number.POSITIVE_INFINITY, // the name changes only with a restart of the server
    head: ({ loaderData }) => ({
        meta: [
            { charSet: "utf-8" },
            { name: "viewport", content: "width=device-width, initial-scale=1" },
            { name: "app-build", content: appBuild() },
            { title: loaderData?.name ?? "" },
        ],
        links: [
            { rel: "preload", as: "font", type: "font/woff2", href: bodyFont, crossOrigin: "anonymous" },
            { rel: "stylesheet", href: styles },
            { rel: "icon", type: "image/png", href: "/bff/icon/192" },
            { rel: "apple-touch-icon", href: "/bff/icon/apple-180" },
        ],
    }),
    component: RootDocument,
});

function RootDocument() {
    const { name } = Route.useLoaderData();
    return (
        <html lang="id">
            <head>
                <HeadContent />
            </head>
            <body className="bg-background text-pretty text-foreground">
                <UpdateStrip />
                <AppName value={name}>
                    <Outlet />
                </AppName>
                <Toaster />
                <Scripts />
            </body>
        </html>
    );
}
