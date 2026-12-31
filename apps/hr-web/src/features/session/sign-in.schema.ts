import type { components } from "@hris/api-client";
import { recoveryCode, signInName, signInPassword, verificationCode } from "@hris/web-core/sign-in";
import { z } from "zod";

type Schemas = components["schemas"];

export const signInForm = z.object({
    name: signInName,
    password: signInPassword,
}) satisfies z.ZodType<Pick<Schemas["HRSignInInput"], "name" | "password">>;
export type SignInValues = z.infer<typeof signInForm>;

/** How the person proves the second step. `way` is a choice of the page, not a field of the API. */
export const codeRequest = z.discriminatedUnion("way", [
    z.object({
        way: z.literal("totp"),
        code: verificationCode,
        password: signInPassword.optional(),
        trust_device: z.boolean(),
    }),
    z.object({ way: z.literal("recovery"), code: recoveryCode, password: signInPassword.optional() }),
    z.object({ way: z.literal("password"), password: signInPassword }),
]) satisfies z.ZodType<Pick<Schemas["HRCodeInput"], "code" | "password" | "trust_device">>;
export type CodeRequest = z.infer<typeof codeRequest>;
export type CodeWay = CodeRequest["way"];

export type CodeValues = { code: string; password: string; trust_device: boolean };

/** The fields of the code page for one way. A field that does not show is not checked. */
export const codeFields = (way: CodeWay, needsPassword: boolean): z.ZodType<CodeValues, CodeValues> =>
    z.object({
        code: { totp: verificationCode, recovery: recoveryCode, password: z.string() }[way],
        password: needsPassword ? signInPassword : z.string(),
        trust_device: z.boolean(),
    });

const target = z.string().max(500).optional().catch(undefined);
export const signInSearch = z.object({
    reason: z.enum(["ended", "restart", "switch"]).optional().catch(undefined),
    redirect: target,
});
export const codeSearch = z.object({ redirect: target });
