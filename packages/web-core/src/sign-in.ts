/**
 * The fields of the sign-in pages of both apps. Each app builds its form from them and checks it against the DTO with
 * `satisfies` (FF02). The limits are those of the contract; the API decides.
 */
import { z } from "zod";

const NAME = "Isi email atau nama pengguna Anda.";
const PASSWORD = "Isi kata sandi Anda.";
const CODE = "Isi 6 angka dari aplikasi autentikator.";
const RECOVERY = "Isi 15 huruf dan angka kode cadangan.";

export const signInName = z.string().trim().min(1, NAME).max(254, NAME);
export const signInPassword = z.string().min(1, PASSWORD).max(512, PASSWORD);
/** A pasted code often carries spaces. */
export const verificationCode = z
    .string()
    .transform((value) => value.replace(/\s/g, ""))
    .pipe(z.string().regex(/^\d{6}$/, CODE));
/** The API ignores spaces, dashes, and the case of the letters, so the value stays as typed. */
export const recoveryCode = z
    .string()
    .max(32, RECOVERY)
    .refine((value) => /^[A-Za-z0-9]{15}$/.test(value.replace(/[\s-]/g, "")), RECOVERY);
