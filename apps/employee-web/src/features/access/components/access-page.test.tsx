import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { onlineManager, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createRouterContext } from "#/lib/router-context";
import { redeemFn } from "../access.functions";
import { AccessPage } from "./access-page";

vi.mock("#/lib/use-app-name", () => ({ useAppName: () => "HRIS Karyawan" }));
vi.mock("../access.functions", () => ({ redeemFn: vi.fn() }));
const send = vi.mocked(redeemFn);

const DEAD = "Tautan ini tidak dapat dipakai lagi";
const DEAD_TEXT = "Tautan mungkin sudah dipakai atau lewat waktunya. Minta tautan baru ke HR perusahaan Anda.";
const LOST =
    "Koneksi terputus sebelum kata sandi terkonfirmasi. Coba masuk dengan kata sandi baru Anda. Jika belum bisa, buka lagi tautan dari WhatsApp.";
const DEAD_AFTER_LOST =
    "Kata sandi baru Anda mungkin sudah tersimpan. Coba masuk lebih dahulu. Jika belum bisa, minta tautan baru ke HR perusahaan Anda.";

beforeEach(() => {
    vi.clearAllMocks();
    window.history.replaceState({}, "", "/access#link-token");
});
afterEach(() => onlineManager.setOnline(true));

const failure = (status: number, code: keyof typeof ERROR_TEXT, details: AppError["details"] = []) =>
    new AppError({ status, code, message: ERROR_TEXT[code], details, requestId: "" });

function renderPage() {
    render(
        <StrictMode>
            {/* the client of the app: its mutation defaults are under test */}
            <QueryClientProvider client={createRouterContext().queryClient}>
                <AccessPage links={{ employee: "/login", hr: "http://hr.test/login" }} />
            </QueryClientProvider>
        </StrictMode>,
    );
}

const password = () => screen.getByLabelText<HTMLInputElement>("Kata Sandi Baru");
const save = () => screen.getByRole("button", { name: "Simpan" });
async function send_(value = "kata sandi baru yang panjang") {
    await userEvent.type(password(), value);
    await userEvent.click(save());
}
function expectButtons() {
    expect(screen.getByRole("link", { name: "Masuk ke Aplikasi Karyawan" }).getAttribute("href")).toBe("/login");
    expect(screen.getByRole("link", { name: "Masuk ke Aplikasi HR" }).getAttribute("href")).toBe(
        "http://hr.test/login",
    );
}

test("AB14: the fragment is gone before the first request, and the token is never shown", async () => {
    let seenByRequest = "not called";
    send.mockImplementation(async () => {
        seenByRequest = window.location.href;
    });
    renderPage();
    expect(window.location.hash).toBe("");
    expect(window.location.pathname).toBe("/access");
    expect(send).not.toHaveBeenCalled();
    expect(document.body.innerHTML).not.toContain("link-token");
    await send_();
    await screen.findByRole("heading", { name: "Kata sandi disimpan" });
    expect(seenByRequest).not.toContain("link-token");
    expect(send.mock.calls[0]?.[0]).toEqual({
        data: { token: "link-token", password: "kata sandi baru yang panjang" },
    });
});

test("AB14: a second link pasted into the open tab loads the page again, so its token leaves the address", () => {
    const reload = vi.spyOn(window.location, "reload").mockImplementation(() => {});
    renderPage();
    window.dispatchEvent(new HashChangeEvent("hashchange")); // a change without a fragment keeps the form
    expect(reload).not.toHaveBeenCalled();
    window.history.replaceState({}, "", "/access#second-link");
    window.dispatchEvent(new HashChangeEvent("hashchange"));
    expect(reload).toHaveBeenCalledOnce();
    reload.mockRestore();
});

test("the field tells the browser it is a new password (FF09), with the help, and the form posts", () => {
    renderPage();
    screen.getByRole("heading", { name: "Buat Kata Sandi" });
    expect(password().autocomplete).toBe("new-password");
    expect(password().className).toContain("min-h-(--control-touch)");
    expect(save().className).toContain("min-h-(--control-touch)");
    expect(save().closest("form")?.getAttribute("method")).toBe("post");
    screen.getByText("Gabungan beberapa kata lebih mudah diingat. Jangan pakai nama Anda.");
});

const RULES = [
    "Minimal 15 karakter (8 dengan kode verifikasi)",
    "Huruf besar dan huruf kecil",
    "Angka",
    "Simbol atau spasi",
    "Tanpa urutan seperti 1111 atau 1234",
];
const meter = () => screen.getByRole("status").textContent;
const ticks = () => screen.getAllByRole("listitem").map((item) => item.textContent);
const expected = (...met: boolean[]) => RULES.map((rule, i) => `${rule}: ${met[i] ? "terpenuhi" : "belum"}`);

test("AC59: the level and the ticks follow each character", async () => {
    renderPage();
    expect(meter()).toBe("");
    expect(ticks()).toEqual(expected());
    await userEvent.type(password(), "k");
    expect(meter()).toBe("Kekuatan: Lemah");
    expect(ticks()).toEqual(expected(false, false, false, false, true));
    await userEvent.type(password(), "Opi-7 su");
    expect(meter()).toBe("Kekuatan: Cukup");
    expect(ticks()).toEqual(expected(false, true, true, true, true));
    await userEvent.type(password(), "su!nek");
    expect(meter()).toBe("Kekuatan: Kuat");
    expect(ticks()).toEqual(expected(true, true, true, true, true));
    await userEvent.type(password(), " pagi");
    expect(meter()).toBe("Kekuatan: Sangat kuat");
    await userEvent.type(password(), "1111");
    expect(meter()).toBe("Kekuatan: Lemah");
    await userEvent.clear(password());
    expect(meter()).toBe("");
});

test("AC59: the field names the rules, and the meter never blocks the button", async () => {
    send.mockResolvedValue(undefined);
    renderPage();
    const described = password().getAttribute("aria-describedby")?.split(" ");
    expect(described).toContain(screen.getByRole("list").id);
    await send_("x");
    await screen.findByRole("heading", { name: "Kata sandi disimpan" });
});

test("AC44: after the save the page says so and shows two buttons", async () => {
    send.mockResolvedValue(undefined);
    renderPage();
    await send_();
    const title = await screen.findByRole("heading", { name: "Kata sandi disimpan" });
    expect(document.activeElement).toBe(title);
    screen.getByText("Pilih aplikasi yang ingin Anda buka, lalu masuk dengan kata sandi baru.");
    screen.getByText("Aplikasi HR hanya untuk staf HR.");
    expectButtons();
    expect(screen.queryByLabelText("Kata Sandi Baru")).toBeNull();
});

test("AC45: a dead link replaces the form and says to ask HR", async () => {
    send.mockRejectedValue(failure(404, "not_found"));
    renderPage();
    await send_();
    await screen.findByRole("heading", { name: DEAD });
    screen.getByText(DEAD_TEXT);
    expect(screen.queryByLabelText("Kata Sandi Baru")).toBeNull();
    expect(screen.queryByText(DEAD_AFTER_LOST)).toBeNull();
});

test.each(["/access", "/access#", `/access#${"t".repeat(129)}`])(
    "%s shows the dead link and sends nothing",
    async (path) => {
        window.history.replaceState({}, "", path);
        renderPage();
        await screen.findByRole("heading", { name: DEAD });
        screen.getByText(DEAD_TEXT);
        expect(window.location.hash).toBe("");
        expect(send).not.toHaveBeenCalled();
    },
);

test.each([
    ["no_connection", 0],
    ["unavailable", 503],
] as const)("a lost answer (%s) has its own text with both buttons, and keeps the form", async (code, status) => {
    send.mockRejectedValue(failure(status, code));
    renderPage();
    await send_();
    expect((await screen.findByRole("alert")).textContent).toContain(LOST);
    expectButtons();
    expect(password().value).toBe("kata sandi baru yang panjang");
    expect(send).toHaveBeenCalledOnce();
});

test("a dead link after a lost answer says the password may be saved", async () => {
    send.mockRejectedValueOnce(failure(0, "no_connection")).mockRejectedValueOnce(failure(404, "not_found"));
    renderPage();
    await send_();
    await screen.findByRole("alert");
    await userEvent.click(save());
    await screen.findByRole("heading", { name: DEAD });
    screen.getByText(DEAD_AFTER_LOST);
    expect(screen.queryByText(DEAD_TEXT)).toBeNull();
    expectButtons();
});

test("a refused password keeps the token and the field, with the text of the API", async () => {
    send.mockRejectedValueOnce(
        failure(422, "validation_failed", [{ path: "password", code: "invalid", message: "too common" }]),
    ).mockResolvedValueOnce(undefined);
    renderPage();
    await send_("passwordpassword");
    await screen.findByText("Too common.");
    expect(password().value).toBe("passwordpassword");
    await userEvent.click(save());
    await screen.findByRole("heading", { name: "Kata sandi disimpan" });
    expect(send.mock.calls[1]?.[0]).toEqual({ data: { token: "link-token", password: "passwordpassword" } });
});

test("AC59: a password that the API refuses is called weak until its text changes", async () => {
    const refusal = "Password must not contain your name.";
    send.mockRejectedValue(
        failure(422, "validation_failed", [{ path: "password", code: "invalid", message: refusal }]),
    );
    renderPage();
    await userEvent.type(password(), "Santoso-sepeda-27");
    expect(meter()).toBe("Kekuatan: Kuat");
    await userEvent.click(save());
    await screen.findByText(refusal);
    expect(meter()).toBe("Kekuatan: Lemah");
    expect(ticks()).toEqual(expected(true, true, true, true, true));
    await userEvent.type(password(), "8");
    expect(screen.queryByText(refusal)).toBeNull();
    expect(meter()).toBe("Kekuatan: Kuat");
});

test("the field cannot change while its text is being checked, so a refusal belongs to the shown text", async () => {
    send.mockReturnValue(new Promise(() => {}));
    renderPage();
    await send_();
    expect(password().readOnly).toBe(true);
});

test("429 is a message of the form, and the field stays", async () => {
    send.mockRejectedValue(failure(429, "rate_limited"));
    renderPage();
    await send_();
    expect((await screen.findByRole("alert")).textContent).toBe(ERROR_TEXT.rate_limited);
    expect(password().value).not.toBe("");
});

test("an empty password shows its message and sends nothing", async () => {
    renderPage();
    await userEvent.click(save());
    await screen.findByText("Isi kata sandi Anda.");
    expect(send).not.toHaveBeenCalled();
});

test("DS-EMP05: without a network the form still sends", async () => {
    onlineManager.setOnline(false);
    send.mockRejectedValue(failure(0, "no_connection"));
    renderPage();
    await send_();
    await screen.findByText(LOST, { exact: false });
    expect(send).toHaveBeenCalledOnce();
});
