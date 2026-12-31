import { expect, test } from "vitest";
import type { z } from "zod";
import { recoveryCode, signInName, signInPassword, verificationCode } from "./sign-in";

const message = (schema: z.ZodType, value: unknown) => schema.safeParse(value).error?.issues[0]?.message;

test("the messages are the copy of ui.md", () => {
    expect(message(signInName, "")).toBe("Isi email atau nama pengguna Anda.");
    expect(message(signInName, "   ")).toBe("Isi email atau nama pengguna Anda.");
    expect(message(signInPassword, "")).toBe("Isi kata sandi Anda.");
    expect(message(verificationCode, "12345")).toBe("Isi 6 angka dari aplikasi autentikator.");
    expect(message(verificationCode, "12345a")).toBe("Isi 6 angka dari aplikasi autentikator.");
    expect(message(recoveryCode, "ABCDE-FGHJK")).toBe("Isi 15 huruf dan angka kode cadangan.");
});

test("a right value passes; a pasted code may carry spaces", () => {
    expect(signInName.parse("sari@contoh.id")).toBe("sari@contoh.id");
    // A password is never trimmed: a space is a part of it.
    expect(signInPassword.parse(" abc ")).toBe(" abc ");
    expect(verificationCode.parse(" 123 456 ")).toBe("123456");
    expect(recoveryCode.safeParse("abcde-fghjk-mnpqr").success).toBe(true);
    expect(recoveryCode.safeParse("ABCDE FGHJK MNPQR").success).toBe(true);
});
