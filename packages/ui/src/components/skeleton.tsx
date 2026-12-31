import type { ComponentProps } from "react";
import { cn } from "../cn";

/** The shape of content that loads. The caller gives the size; a screen reader skips it. */
export function Skeleton({ className, ...props }: ComponentProps<"div">) {
    return <div aria-hidden className={cn("rounded-md bg-muted motion-safe:animate-pulse", className)} {...props} />;
}
