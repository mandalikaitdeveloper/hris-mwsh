import type { ReactNode } from "react";

/** The sign-in floorplan of docs/DESIGN.md → Layout: one centered card, at most 420px wide. */
export function SignInCard({ children }: { children: ReactNode }) {
    return (
        <main className="grid flex-1 place-items-center p-4">
            <div className="flex w-full max-w-105 flex-col gap-5 rounded-md border border-border bg-card p-6">
                {children}
            </div>
        </main>
    );
}
