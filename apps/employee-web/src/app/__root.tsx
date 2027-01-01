import bodyFont from "@hris/ui/body-font";
import { Toaster } from "@hris/ui/toaster";
import { createRootRouteWithContext, HeadContent, Outlet, Scripts } from "@tanstack/react-router";
import "#/lib/install-prompt"; // keeps the offer of the browser from the start (AC54)
import { NetworkStrip } from "#/components/layout/network-strip";
import { UpdateStrip } from "#/components/layout/update-strip";
import { appBuild } from "#/lib/app-build";
import { appInfoFn } from "#/lib/app-info";
import type { RouterContext } from "#/lib/router-context";
import styles from "#/styles.css?url";

export const Route = createRootRouteWithContext<RouterContext>()({
    loader: () => appInfoFn(),
    staleTime: Number.POSITIVE_INFINITY, // the name changes only with a restart of the server
    head: ({ loaderData }) => ({
        meta: [
            { charSet: "utf-8" },
            { name: "viewport", content: "width=device-width, initial-scale=1, viewport-fit=cover" },
            { name: "app-build", content: appBuild() },
            { title: loaderData?.name ?? "" },
        ],
        links: [
            { rel: "preload", as: "font", type: "font/woff2", href: bodyFont, crossOrigin: "anonymous" },
            { rel: "stylesheet", href: styles },
            { rel: "manifest", href: "/manifest.webmanifest" },
            { rel: "icon", type: "image/png", href: "/bff/icon/192" },
            { rel: "apple-touch-icon", href: "/bff/icon/apple-180" },
        ],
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
                {/* One column of at most 640px (DS-EMP02). The brand frame keeps the top and bottom safe areas (DS-EMP04). */}
                <div className="mx-auto flex min-h-dvh w-full max-w-160 flex-col pr-[env(safe-area-inset-right)] pl-[env(safe-area-inset-left)] text-body text-pretty wrap-anywhere">
                    <div className="flex flex-col gap-2 bg-card px-2 pt-[calc(env(safe-area-inset-top)+0.5rem)] pb-2 empty:hidden">
                        <NetworkStrip />
                        <UpdateStrip />
                    </div>
                    <Outlet />
                </div>
                <Toaster />
                <Scripts />
            </body>
        </html>
    );
}
