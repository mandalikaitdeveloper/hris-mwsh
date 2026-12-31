import { AppError } from "@hris/web-core/app-error";
import { type LucideIcon, WifiOff } from "lucide-react";

/** The icon of an error `Alert` for a lost network (ui.md → Icons). Nothing keeps the icon of the tone. */
export const offlineIcon = (cause: unknown): LucideIcon | undefined =>
    cause instanceof AppError && cause.code === "no_connection" ? WifiOff : undefined;
