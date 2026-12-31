import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

export function Textarea({ className, rows = 3, ...props }: ComponentProps<"textarea">) {
    return (
        <textarea
            rows={rows}
            className={cn(
                "w-full min-w-0 rounded-md border border-input bg-card px-3 py-2 text-field text-foreground",
                "placeholder:text-muted-foreground disabled:opacity-50 aria-invalid:border-destructive",
                focusRing,
                className,
            )}
            {...props}
        />
    );
}
