import { afterEach, expect, test, vi } from "vitest";
import { AppError, errorText, isUncertain, webError } from "./app-error";
import { formatDate, formatDateTime, formatDuration, formatRupiah, formatTime } from "./format";
import { applyFormError } from "./form-error";
import { ERROR_TEXT, fieldText, UI_TEXT } from "./messages";
import { createServerFnFetch } from "./server-fn-fetch";
import { appError } from "./server/api-error";

afterEach(() => vi.unstubAllGlobals());
const id = "7f3a91c2-0000-4000-8000-000000000000";

test("the sign-in errors and the sentences of both apps follow the copy table of ui.md", () => {
    expect(ERROR_TEXT.import_has_errors).toBe(
        "Berkas belum bisa diimpor. Perbaiki baris yang salah, lalu unggah lagi.",
    );
    expect(ERROR_TEXT.invalid_credentials).toBe("Nama pengguna atau kata sandi salah. Coba lagi.");
    expect(ERROR_TEXT.rate_limited).toBe("Terlalu banyak percobaan. Tunggu paling lama 15 menit, lalu coba lagi.");
    expect(UI_TEXT.sessionEnded).toBe("Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan.");
    expect(UI_TEXT.switchFailed).toBe("Aplikasi ini belum dapat dibuka dari sana. Masuk di sini untuk melanjutkan.");
    expect(UI_TEXT.forgotPassword).toBe(
        "Hubungi HR perusahaan Anda. HR akan mengirim tautan lewat WhatsApp untuk membuat kata sandi baru.",
    );
    expect(UI_TEXT.switching).toBe("Membuka aplikasi...");
    expect(UI_TEXT.greeting("Sari Wulandari")).toBe("Selamat datang, Sari Wulandari");
});

test("a known code has its text, and a feature can replace it", () => {
    const cause = appError(409, "invalid_state", id);
    expect(errorText(cause)).toBe(ERROR_TEXT.invalid_state);
    expect(errorText(cause, { invalid_state: "Cuti ini sudah disetujui." })).toBe("Cuti ini sudah disetujui.");
});

test("an unknown code and a failure of the system show a help code, never the code itself", () => {
    expect(errorText(appError(409, "quota_xyz", id))).toBe(`${ERROR_TEXT.unknown} Kode bantuan: 7F3A91C2.`);
    expect(errorText(appError(500, "internal", id))).toBe(`${ERROR_TEXT.internal} Kode bantuan: 7F3A91C2.`);
});

test("a defect in the browser never shows its own message (FS06)", () => {
    expect(errorText(new TypeError("Cannot read properties of undefined"))).toBe(ERROR_TEXT.internal);
});

test("no text uses a technical word", () => {
    const words = /\b(server|sesi|token|payload|null|error|valid|sinkron\w*|request|input)\b/i;
    for (const text of Object.values(ERROR_TEXT)) expect(text).not.toMatch(words);
});

test("a field text comes from the feature, the detail code, or the API", () => {
    const detail = { path: "name", code: "taken", message: "x" };
    expect(fieldText(detail, { "name.taken": "Nama ini sudah dipakai." })).toBe("Nama ini sudah dipakai.");
    expect(fieldText(detail)).toBe("Sudah dipakai. Gunakan yang lain.");
    expect(fieldText({ path: "password", code: "too_common", message: "kata sandi terlalu umum" })).toBe(
        "Kata sandi terlalu umum.",
    );
});

test("a moment shows its zone, a date is never shifted, money is the same on both sides (FD08)", () => {
    const moment = "2027-01-31T18:30:00Z";
    expect(formatTime(moment, "Asia/Jakarta")).toBe("01.30 WIB");
    expect(formatDateTime(moment, "Asia/Makassar")).toBe("1 Feb 2027, 02.30 WITA");
    expect(formatDateTime(moment, "Asia/Jayapura")).toBe("1 Feb 2027, 03.30 WIT");
    expect(formatDate("2027-08-17")).toBe("17 Agu 2027");
    expect(formatRupiah(1_500_000)).toBe("Rp1.500.000");
    expect(formatRupiah(-2_000)).toBe("-Rp2.000");
    expect([0, 45, 60, 80].map(formatDuration)).toEqual(["0 menit", "45 menit", "1 jam", "1 jam 20 menit"]);
});

const answer = (status: number, headers: Record<string, string>) => {
    const dispatchEvent = vi.fn();
    vi.stubGlobal("window", { dispatchEvent });
    vi.stubGlobal("fetch", () => Promise.resolve(new Response("<html>", { status, headers })));
    return { call: createServerFnFetch(() => "new")("/_serverFn/x"), dispatchEvent };
};

test("a server of another release asks for a reload; its missing function is no lost save (FA15)", async () => {
    const { call, dispatchEvent } = answer(500, { "X-App-Build": "old" });
    const cause = await call.catch((error: unknown) => error);
    expect(cause).toMatchObject({ code: "app_outdated" });
    expect(isUncertain(cause)).toBe(false);
    expect(dispatchEvent).toHaveBeenCalledOnce();
});

test("an error page of the proxy becomes a text, and its save is uncertain", async () => {
    const cause = await answer(502, {}).call.catch((error: unknown) => error);
    expect(cause).toMatchObject({ code: "unavailable" });
    expect(isUncertain(cause)).toBe(true);
});

test("a lost network is uncertain; an aborted read stays an abort", async () => {
    vi.stubGlobal("fetch", () => Promise.reject(new TypeError("Failed to fetch")));
    const call = createServerFnFetch(() => "a");
    const cause = await call("/x").catch((error: unknown) => error);
    expect(cause).toMatchObject({ code: "no_connection" });
    expect(isUncertain(cause)).toBe(true);
    const aborted = await call("/x", { signal: AbortSignal.abort() }).catch((error: unknown) => error);
    expect(aborted).not.toBeInstanceOf(AppError);
    expect(webError(0, "no_connection").message).toBe(ERROR_TEXT.no_connection);
});

test("an error that no field shows is not lost beside a field error (FF06)", () => {
    const setError = vi.fn();
    const form = { getValues: () => ({ name: "" }), setError } as unknown as Parameters<typeof applyFormError>[0]; // reason: the two used members
    const details = [
        { path: "name", code: "required", message: "x" },
        { path: "quota", code: "invalid", message: "x" },
    ];
    applyFormError(form, appError(422, "validation_failed", id, details));
    expect(setError.mock.calls.map(([path, { message }]) => [path, message])).toEqual([
        ["name", "Wajib diisi."],
        ["root.server", ERROR_TEXT.validation_failed],
    ]);
});

test("the form message keeps the code of the failure, for the icon of its alert", () => {
    const setError = vi.fn();
    const form = { getValues: () => ({}), setError } as unknown as Parameters<typeof applyFormError>[0]; // reason: the two used members
    applyFormError(form, webError(0, "no_connection"));
    expect(setError).toHaveBeenCalledWith("root.server", { type: "no_connection", message: ERROR_TEXT.no_connection });
});
