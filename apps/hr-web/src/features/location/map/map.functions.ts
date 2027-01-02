import { createServerFn } from "@tanstack/react-start";
import { env } from "#/server/env";

// public: the address of the map style is no secret: the policy of every page names its host (ADR 0029).
export const mapStyleFn = createServerFn().handler(() => ({ styleUrl: env.MAP_STYLE_URL ?? null }));
