import { CircleAlert, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: a new function would focus on each render

/**
 * The message of a failed save, directly below the fields and above the button. It takes the focus (DS-M01). It is a
 * line and an icon, not a box: `Alert` is the box, for the reason of a visit and for the shell.
 */
export function FormAlert({ icon: Icon = CircleAlert, children }: { icon?: LucideIcon; children?: ReactNode }) {
    if (!children) return null;
    return (
        <div
            role="alert"
            ref={focus}
            tabIndex={-1}
            className="-mt-2 flex items-start gap-2 rounded-md text-help text-destructive focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-hidden"
        >
            <Icon aria-hidden className="mt-px size-4.5 shrink-0" />
            <div className="flex min-w-0 flex-1 flex-col items-start gap-2 wrap-anywhere">{children}</div>
        </div>
    );
}
