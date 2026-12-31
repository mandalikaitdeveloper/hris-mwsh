import { UI_TEXT } from "@hris/web-core/messages";
import type { ReactNode } from "react";

/** The sign-in floorplan of ui.md: the pages of the change are outside the sign-in layout. */
export function SwitchCard({ children }: { children: ReactNode }) {
    return (
        <main className="grid min-h-dvh place-items-center p-4">
            <div className="flex w-full max-w-md flex-col gap-4 rounded-md border border-border bg-card p-6">
                {children}
            </div>
        </main>
    );
}

export const SwitchWait = () => (
    <SwitchCard>
        <p role="status">{UI_TEXT.switching}</p>
    </SwitchCard>
);
