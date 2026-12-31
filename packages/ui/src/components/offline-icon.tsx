import { type LucideIcon, WifiOff } from "lucide-react";

/**
 * The icon of an error alert for a lost network (DS-N06). It takes a failure by its `code`, or a form error by its
 * `type`. Anything else gives nothing, and the alert keeps the icon of its tone.
 */
export function offlineIcon(failure: unknown): LucideIcon | undefined {
    const { code, type } = (failure ?? {}) as { code?: unknown; type?: unknown }; // reason: any thrown value
    return code === "no_connection" || type === "no_connection" ? WifiOff : undefined;
}
