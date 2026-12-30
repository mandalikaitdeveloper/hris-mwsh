import { z } from "zod";

/** What a browser tab works in (ADR 0008). It comes from the URL. It is a claim: the API decides. */
export const activeContext = z.discriminatedUnion("kind", [
    z.object({ kind: z.literal("company"), companyId: z.uuid() }),
    z.object({ kind: z.literal("group") }),
]);
export type ActiveContext = z.infer<typeof activeContext>;

export const company = (companyId: string): ActiveContext => ({ kind: "company", companyId });
export const group: ActiveContext = { kind: "group" };
