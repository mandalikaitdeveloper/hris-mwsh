import type { ReactNode } from "react";

/** The sign-in card of DESIGN.md → Layout: centered, at most 420px wide. */
export function CardPage({ children }: { children: ReactNode }) {
    return (
        <main className="grid min-h-dvh place-items-center p-4">
            <div className="flex w-full max-w-105 flex-col gap-4 rounded-md border border-border bg-card p-6">
                {children}
            </div>
        </main>
    );
}
