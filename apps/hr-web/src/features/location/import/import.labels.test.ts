import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { expect, test } from "vitest";
import { failureText, importProblem } from "./import.labels";

const refused = (status: number, code: string, detail?: { path: string; code: string }) =>
    new AppError({
        status,
        code,
        // The server side gives each code its text of `messages.ts` (FU12).
        message: code in ERROR_TEXT ? ERROR_TEXT[code as keyof typeof ERROR_TEXT] : "x",
        details: detail ? [{ ...detail, message: "English text of the API" }] : [],
        requestId: "",
    });
const file = (code: string, path = "file") => refused(422, "validation_failed", { path, code });

test.each([
    ["file_type", "file", "Berkas ini bukan CSV. Di Excel, simpan sebagai CSV UTF-8."],
    ["file_broken", "7", "Berkas rusak di baris 7."],
    ["column_missing", "Kecamatan", "Kolom Kecamatan tidak ada."],
    ["column_repeated", "Kode", "Kolom Kode ada dua kali."],
    ["too_many_rows", "file", "Berkas berisi lebih dari 500 baris."],
    ["no_rows", "file", "Berkas tidak berisi data."],
])("the detail %s becomes its own text", (code, path, text) => {
    expect(importProblem(file(code, path), "company")).toBe(text);
});

test("a foreign template names the other one", () => {
    expect(importProblem(file("column_foreign"), "company")).toBe(
        "Berkas ini memakai template Grup. Unduh template Perusahaan.",
    );
    expect(importProblem(file("column_foreign"), "group")).toBe(
        "Berkas ini memakai template Perusahaan. Unduh template Grup.",
    );
});

test("413, 409, and 429 have their texts", () => {
    expect(importProblem(refused(413, "payload_too_large"), "company")).toBe("Berkas lebih besar dari 1 MB.");
    expect(importProblem(refused(409, "invalid_state"), "company")).toBe(
        "Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai.",
    );
    expect(importProblem(refused(409, "import_has_errors"), "company")).toBe(
        "Berkas belum bisa diimpor. Perbaiki baris yang salah, lalu unggah lagi.",
    );
    expect(importProblem(refused(429, "rate_limited"), "company")).toBe(ERROR_TEXT.rate_limited);
});

test("each failure of a run has its text", () => {
    expect(failureText("rows_changed", 1)).toBe("Data berubah setelah pemeriksaan, dan 1 baris menjadi salah.");
    expect(failureText("right_lost", 0)).toBe("Hak impor sudah dicabut.");
    expect(failureText("stopped", 0)).toBe("Impor berhenti. Coba lagi.");
    expect(failureText("busy", 0)).toBe("Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai.");
});
