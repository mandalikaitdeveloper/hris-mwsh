import type { PasswordRules, PasswordStrength } from "./password-strength";

/** The copy table of `docs/modules/auth/ui.md`, word by word. Both web apps use it for a new password. */
export const PASSWORD_METER_TEXT = {
    levels: { 0: "", 1: "Lemah", 2: "Cukup", 3: "Kuat", 4: "Sangat kuat" } satisfies Record<
        PasswordStrength["level"],
        string
    >,
    hint: "Gabungan beberapa kata lebih mudah diingat. Jangan pakai nama Anda.",
};

/** In the order of the list on the page. */
export const PASSWORD_RULE_TEXT = {
    length: "Minimal 15 karakter (8 dengan verifikasi dua langkah)",
    letters: "Huruf besar dan huruf kecil",
    digit: "Angka",
    symbol: "Simbol atau spasi",
    simple: "Tidak berulang atau berurutan, misalnya 1111 atau 1234",
} satisfies Record<keyof PasswordRules, string>;
