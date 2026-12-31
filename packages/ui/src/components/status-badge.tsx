import type { ReactNode } from "react";
import { cn } from "../cn";

const TONES = {
    success: "border-success/25 bg-success/10 text-success",
    warning: "border-warning/25 bg-warning/10 text-warning",
    destructive: "border-destructive/25 bg-destructive/10 text-destructive",
    info: "border-info/25 bg-info/10 text-info",
    neutral: "border-border bg-muted text-muted-foreground",
};

export type StatusTone = keyof typeof TONES;

/** The text says the state; the tone only helps the eye (DS-A05, DS-C08). */
export function StatusBadge({ tone, children }: { tone: StatusTone; children: ReactNode }) {
    return (
        <span
            className={cn(
                "inline-flex items-center rounded-full border px-2 py-0.5 text-[0.6875rem] font-black tracking-wider whitespace-nowrap uppercase",
                TONES[tone],
            )}
        >
            {children}
        </span>
    );
}
