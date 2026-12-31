import { IconTitle } from "@hris/ui/icon-title";
import type { LucideIcon } from "lucide-react";

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per page, not per render

/** The `h1` of a page in the shell that is one form. It takes the focus after a navigation (DS-A07). */
export function PageTitle({ icon, children }: { icon: LucideIcon; children: string }) {
    return (
        <IconTitle icon={icon}>
            <h1 ref={focus} tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                {children}
            </h1>
        </IconTitle>
    );
}
