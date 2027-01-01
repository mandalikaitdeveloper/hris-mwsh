import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

/** Room for the icon and the end button, so the text, typed or autofilled, never runs under one. */
export const fieldPadding = (start: boolean, end?: "default" | "touch") =>
    [start && "pl-10", end && (end === "touch" ? "pr-12" : "pr-10")].filter(Boolean).join(" ");

type Props = { icon?: LucideIcon; children: ReactNode };

/** A control with an icon at its start. A click on the icon goes through to the control (DS-N06). */
export function FieldBox({ icon: Icon, children }: Props) {
    return (
        <div className="relative">
            {children}
            {Icon && (
                <Icon
                    aria-hidden
                    className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                />
            )}
        </div>
    );
}
