import type { components } from "@hris/api-client";
import { signInPassword } from "@hris/web-core/sign-in";
import { z } from "zod";

type Schemas = components["schemas"];

/** The token of a link, with the limits of the contract. */
export const linkToken = z.string().min(1).max(128);

/** The API decides the rules of a new password. The form only refuses an empty or far too long one. */
export const accessForm = z.object({ password: signInPassword });
export type AccessValues = z.infer<typeof accessForm>;

export const redeemRequest = accessForm.extend({ token: linkToken }) satisfies z.ZodType<Schemas["RedeemLinkInput"]>;
export type RedeemRequest = z.infer<typeof redeemRequest>;
