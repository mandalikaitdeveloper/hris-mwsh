import type { components } from "@hris/api-client";
import { z } from "zod";

/** base64url text, like the parts of the fragment (`@hris/web-core/switch-fragment`). */
const part = z.string().regex(/^[A-Za-z0-9_-]{1,100}$/);

export const switchSend = z.object({ state: part });
export const switchReceive = z.object({
    key: part,
    state: part,
}) satisfies z.ZodType<components["schemas"]["HandoffInput"]>;
