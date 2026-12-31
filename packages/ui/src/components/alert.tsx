import { CircleAlert, CircleCheck, Info, type LucideIcon } from "lucide-react";
import type { ComponentProps } from "react";
import { cn } from "../cn";

const TONES = {
    error: { icon: CircleAlert, colors: "border-destructive/25 bg-destructive/10 text-destructive" },
    info: { icon: Info, colors: "border-info/25 bg-info/10 text-info" },
    success: { icon: CircleCheck, colors: "border-success/25 bg-success/10 text-success" },
};

type Props = ComponentProps<"div"> & { tone?: keyof typeof TONES; icon?: LucideIcon };

/** `error` interrupts a screen reader; the other tones wait (DS-M01, DS-M09). The icon helps the eye (DS-N06). */
export function Alert({ tone = "error", icon, className, children, ...props }: Props) {
    const Icon = icon ?? TONES[tone].icon;
    return (
        <div
            role={tone === "error" ? "alert" : "status"}
            className={cn(
                "flex items-center gap-2 rounded-md border p-3 text-body",
                "focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-hidden",
                TONES[tone].colors,
                className,
            )}
            {...props}
        >
            <Icon aria-hidden className="size-4 shrink-0" />
            <div className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-3 wrap-anywhere">
                {children}
            </div>
        </div>
    );
}
