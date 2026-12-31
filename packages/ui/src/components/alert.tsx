import type { ComponentProps } from "react";
import { cn } from "../cn";

type Props = ComponentProps<"div"> & { tone?: "error" | "info" };

/** `error` interrupts a screen reader; `info` waits (DS-M01, DS-M09). */
export function Alert({ tone = "error", className, ...props }: Props) {
    return (
        <div
            role={tone === "error" ? "alert" : "status"}
            className={cn(
                "flex flex-wrap items-center justify-between gap-3 rounded-md border p-3 text-sm outline-none",
                "focus-visible:ring-2 focus-visible:ring-ring",
                tone === "error"
                    ? "border-destructive/25 bg-destructive/10 text-destructive"
                    : "border-info/25 bg-info/10 text-info",
                className,
            )}
            {...props}
        />
    );
}
