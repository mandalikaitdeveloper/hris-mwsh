import type { ReactNode } from "react";

/** The sign-in card of DESIGN.md → Layout: centered, at most 420px wide. */
export function CardPage({ children }: { children: ReactNode }) {
    // A column of `minmax(0,1fr)` and padding in `min()`: large text must not widen the page (WCAG 1.4.4).
    return (
        <main className="grid min-h-dvh grid-cols-[minmax(0,1fr)] place-items-center p-[min(1rem,4vw)]">
            <div className="flex w-full max-w-105 min-w-0 flex-col gap-4 rounded-md border border-border bg-card p-[min(1.5rem,5vw)] wrap-anywhere">
                {children}
            </div>
        </main>
    );
}
