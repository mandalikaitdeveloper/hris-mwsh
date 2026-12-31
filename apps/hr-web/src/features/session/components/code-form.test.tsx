import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { finishWithCodeFn, startOverFn } from "../sign-in.functions";
import { CodeForm } from "./code-form";

vi.mock("../sign-in.functions", () => ({ finishWithCodeFn: vi.fn(), startOverFn: vi.fn() }));
const send = vi.mocked(finishWithCodeFn);
const onDone = vi.fn();
const onRestart = vi.fn();
const onStartOver = vi.fn();

beforeEach(() => vi.clearAllMocks());

const refused = () =>
    new AppError({
        status: 401,
        code: "invalid_credentials",
        message: ERROR_TEXT.invalid_credentials,
        details: [],
        requestId: "",
    });

function renderForm({ needs_password = false, has_device = false } = {}) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <CodeForm
                needsPassword={needs_password}
                hasDevice={has_device}
                onDone={onDone}
                onRestart={onRestart}
                onStartOver={onStartOver}
            />
        </QueryClientProvider>,
    );
}

const code = () => screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
const password = () => screen.getByLabelText<HTMLInputElement>("Kata Sandi");
const button = (name: string) => screen.getByRole("button", { name });
const trust = () => screen.queryByRole("checkbox", { name: "Percayai perangkat ini selama 30 hari" });

test("the code form: one numeric field, the trust box off, no password (FF09)", () => {
    renderForm();
    expect(code().autocomplete).toBe("one-time-code");
    expect(code().inputMode).toBe("numeric");
    expect(screen.queryByLabelText("Kata Sandi")).toBeNull();
    expect(trust()?.getAttribute("aria-checked")).toBe("false");
    screen.getByText("Jangan pilih di komputer yang dipakai bersama.");
    screen.getByText("HP hilang dan kode cadangan tidak ada? Hubungi HR perusahaan Anda.");
    expect(button("Lanjut").closest("form")?.getAttribute("method")).toBe("post");
});

test("a pasted code with spaces is sent with trust_device", async () => {
    send.mockResolvedValue({ next: "session" });
    renderForm();
    await userEvent.click(code());
    await userEvent.paste("123 456");
    await userEvent.click(trust() as HTMLElement);
    await userEvent.click(button("Lanjut"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { way: "totp", code: "123456", trust_device: true } });
});

test("a short code shows its message and sends nothing", async () => {
    renderForm();
    await userEvent.type(code(), "12");
    await userEvent.click(button("Lanjut"));
    await screen.findByText("Isi 6 angka dari aplikasi autentikator.");
    expect(send).not.toHaveBeenCalled();
});

test("a recovery code uses the same field, hides the trust box, and switches back (AC7)", async () => {
    send.mockResolvedValue({ next: "session" });
    renderForm();
    await userEvent.type(code(), "12");
    await userEvent.click(button("Pakai kode cadangan"));
    expect(code().value).toBe("");
    expect(trust()).toBeNull();
    screen.getByText("Isi salah satu kode cadangan yang Anda simpan. Setiap kode hanya berlaku satu kali.");
    await userEvent.click(button("Pakai kode verifikasi"));
    expect(trust()).not.toBeNull();
    await userEvent.click(button("Pakai kode cadangan"));
    await userEvent.click(button("Lanjut"));
    await screen.findByText("Isi 15 huruf dan angka kode cadangan.");
    await userEvent.type(code(), "aaaaa-bbbbb-ccc00");
    await userEvent.click(button("Lanjut"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { way: "recovery", code: "AAAAA-BBBBB-CCC00" } });
});

test("AC50: needs_password shows the password field with its help, and sends it", async () => {
    send.mockResolvedValue({ next: "session" });
    renderForm({ needs_password: true });
    screen.getByText("Kata sandi diminta lagi karena sudah lebih dari 8 jam.");
    await userEvent.click(button("Lanjut"));
    await screen.findByText("Isi kata sandi Anda.");
    await userEvent.type(password(), "rahasia");
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Lanjut"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(send.mock.calls[0]?.[0]).toEqual({
        data: { way: "totp", code: "123456", password: "rahasia", trust_device: false },
    });
});

test("a trusted browser asks for the password alone; after a refusal for both (AC32)", async () => {
    send.mockRejectedValue(refused());
    renderForm({ needs_password: true, has_device: true });
    expect(screen.queryByLabelText("Kode Verifikasi")).toBeNull();
    button("Pakai kode verifikasi");
    await userEvent.type(password(), "salah");
    await userEvent.click(button("Lanjut"));
    const alert = await screen.findByRole("alert");
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { way: "password", password: "salah" } });
    expect(alert.textContent).toBe("Isian tidak sesuai. Coba lagi dengan kode terbaru, atau pilih Masuk dari Awal.");
    expect(document.activeElement).toBe(alert);
    expect(password().value).toBe("");
    expect(code().value).toBe("");
});

test("the second way on a trusted browser shows password and code", async () => {
    renderForm({ needs_password: true, has_device: true });
    await userEvent.click(button("Pakai kode verifikasi"));
    password();
    code();
});

test("a device without a needed password asks for the code", () => {
    renderForm({ has_device: true });
    code();
    expect(screen.queryByLabelText("Kata Sandi")).toBeNull();
});

test("a 401 empties the password and keeps the code", async () => {
    send.mockRejectedValue(refused());
    renderForm({ needs_password: true });
    await userEvent.type(password(), "salah");
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Lanjut"));
    await screen.findByRole("alert");
    expect(password().value).toBe("");
    expect(code().value).toBe("123456");
});

test("429 keeps every field", async () => {
    send.mockRejectedValue(
        new AppError({
            status: 429,
            code: "rate_limited",
            message: ERROR_TEXT.rate_limited,
            details: [],
            requestId: "",
        }),
    );
    renderForm({ needs_password: true });
    await userEvent.type(password(), "rahasia");
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Lanjut"));
    await screen.findByRole("alert");
    expect(password().value).toBe("rahasia");
    expect(code().value).toBe("123456");
});

test("a started sign-in that is gone asks for a new start", async () => {
    send.mockResolvedValue({ next: "restart" });
    renderForm();
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Lanjut"));
    await waitFor(() => expect(onRestart).toHaveBeenCalled());
    expect(onDone).not.toHaveBeenCalled();
});

test("Masuk dari Awal removes the started sign-in, then leaves", async () => {
    vi.mocked(startOverFn).mockResolvedValue(undefined);
    renderForm();
    await userEvent.click(button("Masuk dari Awal"));
    await waitFor(() => expect(onStartOver).toHaveBeenCalled());
    expect(startOverFn).toHaveBeenCalledOnce();
});
