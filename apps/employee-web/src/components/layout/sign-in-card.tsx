import { getRouteApi } from "@tanstack/react-router";
import { createContext, type ReactNode, useContext } from "react";

const InCard = createContext(false);
const root = getRouteApi("__root__");

/**
 * The sign-in floorplan of docs/DESIGN.md → Layout: one centered card, at most 420px wide. The column may be narrower
 * than its content, and the paddings stop growing with the text, so 320px with a 200% font does not overflow.
 */
export function SignInCard({ children }: { children: ReactNode }) {
    return (
        <main className="grid flex-1 grid-cols-[minmax(0,1fr)] place-items-center p-[min(1rem,5vw)]">
            <div className="flex w-full max-w-105 min-w-0 flex-col gap-5 rounded-md border border-border bg-card p-[min(1.5rem,7vw)]">
                <InCard value>{children}</InCard>
            </div>
        </main>
    );
}

/**
 * The card with the brand of the deployment above (AC57). A page that renders inside another such card, such as an
 * error of the sign-in page, keeps that card and draws no second one.
 */
export function BrandCard({ children }: { children: ReactNode }) {
    // The root loader can be the part that failed: then there is no name.
    const name = root.useLoaderData({ select: (data) => data?.name });
    if (useContext(InCard)) return children;
    return (
        <SignInCard>
            <div className="flex items-center justify-center gap-3">
                <img src="/bff/icon/192" alt="" width={40} height={40} className="size-10 shrink-0" />
                <p className="min-w-0 text-lg font-semibold">{name}</p>
            </div>
            {children}
        </SignInCard>
    );
}
