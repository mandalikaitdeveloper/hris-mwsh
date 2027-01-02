import { createServerFn } from "@tanstack/react-start";
import { env } from "#/server/env";
import { sessionOnly } from "#/server/operation";

// The address can hold a key of the tile service, so only a signed-in person reads it (ADR 0029).
export const mapStyleFn = createServerFn()
    .middleware([sessionOnly])
    .handler(() => ({ styleUrl: env.MAP_STYLE_URL ?? null }));
