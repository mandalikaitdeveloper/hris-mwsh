import { z } from "zod";

export const signInForm = z.object({
    email: z.email("Isi alamat email yang benar.").max(254),
    password: z.string().min(1, "Isi kata sandi.").max(200),
});
export type SignInForm = z.infer<typeof signInForm>;

export const signInSearch = z.object({
    reason: z.enum(["ended"]).optional().catch(undefined),
    redirect: z.string().max(500).optional().catch(undefined),
});
