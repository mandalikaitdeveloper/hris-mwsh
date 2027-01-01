import type { components } from "@hris/api-client";
import { signInName, signInPassword } from "@hris/web-core/sign-in";
import { z } from "zod";

type Schemas = components["schemas"];

export const signInForm = z.object({
    name: signInName,
    password: signInPassword,
}) satisfies z.ZodType<Schemas["SignInInput"]>;
export type SignInValues = z.infer<typeof signInForm>;

export const signInSearch = z.object({
    reason: z.enum(["ended", "switch"]).optional().catch(undefined),
    redirect: z.string().max(500).optional().catch(undefined),
});
