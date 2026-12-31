import type { components } from "@hris/api-client";
import { signInPassword, verificationCode } from "@hris/web-core/sign-in";
import { z } from "zod";

type Schemas = components["schemas"];

export const confirmRequest = z.object({
    code: verificationCode,
    password: signInPassword.optional(),
}) satisfies z.ZodType<Pick<Schemas["ChallengeCodeInput"], "code" | "password">>;
export type ConfirmRequest = z.infer<typeof confirmRequest>;

export type ConfirmValues = { code: string; password: string };

/** The fields of the setup. A field that does not show is not checked. */
export const confirmFields = (needsPassword: boolean): z.ZodType<ConfirmValues, ConfirmValues> =>
    z.object({ code: verificationCode, password: needsPassword ? signInPassword : z.string() });

export const newCodesRequest = z.object({
    code: verificationCode,
}) satisfies z.ZodType<Schemas["NewRecoveryCodesInput"]>;
export type NewCodesRequest = z.infer<typeof newCodesRequest>;
