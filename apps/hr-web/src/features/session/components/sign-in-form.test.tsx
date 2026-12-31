import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { signInFn } from "../sign-in.functions";
import { SignInForm } from "./sign-in-form";

vi.mock("../sign-in.functions", () => ({ signInFn: vi.fn() }));
const send = vi.mocked(signInFn);
const onNext = vi.fn();

beforeEach(() => vi.clearAllMocks());

const failure = (status: number, code: keyof typeof ERROR_TEXT) =>
    new AppError({ status, code, message: ERROR_TEXT[code], details: [], requestId: "" });

function renderForm(reason?: "ended" | "restart" | "switch") {
    const queryClient = new QueryClient();
    queryClient.setQueryData(["old"], 1);
    render(
        <QueryClientProvider client={queryClient}>
            <SignInForm reason={reason} onNext={onNext} />
        </QueryClientProvider>,
    );
    return queryClient;
}

const name = () => screen.getByLabelText<HTMLInputElement>("Email atau Nama Pengguna");
const password = () => screen.getByLabelText<HTMLInputElement>("Kata Sandi");
const submit = () => screen.getByRole("button", { name: "Masuk" });

const invalid = () => [name(), password()].map((field) => field.getAttribute("aria-invalid"));
// What a screen reader says after each field.
const described = () =>
    [name(), password()].map((field) =>
        (field.getAttribute("aria-describedby") ?? "")
            .split(" ")
            .map((id) => document.getElementById(id)?.textContent ?? "")
            .join(""),
    );
const REFUSED = "Nama pengguna atau kata sandi salah. Coba lagi.";

async function fill() {
    await userEvent.type(name(), "sari");
    await userEvent.type(password(), "rahasia");
}

test("the fields tell the browser what they are (FF09), and the form posts", () => {
    renderForm();
    expect(name().autocomplete).toBe("username");
    expect(password().autocomplete).toBe("current-password");
    expect(submit().closest("form")?.getAttribute("method")).toBe("post");
});

test.each([
    ["ended", "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan."],
    ["restart", "Waktu verifikasi sudah habis. Masukkan kata sandi Anda lagi."],
    ["switch", "Aplikasi ini belum dapat dibuka dari sana. Masuk di sini untuk melanjutkan."],
] as const)("the reason %s shows its alert", (reason, text) => {
    renderForm(reason);
    expect(screen.getByRole("status").textContent).toBe(text);
});

test("empty fields show their messages and send nothing (FF01)", async () => {
    renderForm();
    await userEvent.click(submit());
    await screen.findByText("Isi email atau nama pengguna Anda.");
    screen.getByText("Isi kata sandi Anda.");
    expect(send).not.toHaveBeenCalled();
});

test("a sign-in clears the cache and hands over next", async () => {
    send.mockResolvedValue({ next: "code" });
    const queryClient = renderForm();
    await fill();
    await userEvent.click(submit());
    await waitFor(() => expect(onNext).toHaveBeenCalledWith("code"));
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { name: "sari", password: "rahasia" } });
    expect(queryClient.getQueryData(["old"])).toBeUndefined();
});

test("a sign-in tells the other tabs of the app (FD10, AB16)", async () => {
    send.mockResolvedValue({ next: "session" });
    const other = new BroadcastChannel("hris-hr");
    const heard = new Promise((resolve) => other.addEventListener("message", ({ data }) => resolve(data)));
    renderForm();
    await fill();
    await userEvent.click(submit());
    expect(await heard).toEqual({ account: "", keys: [] });
    other.close();
});

test("a 401 empties the password, keeps the name, and focuses the alert", async () => {
    send.mockRejectedValue(failure(401, "invalid_credentials"));
    renderForm();
    await fill();
    await userEvent.click(submit());
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe("Nama pengguna atau kata sandi salah. Coba lagi.");
    expect(document.activeElement).toBe(alert);
    expect(password().value).toBe("");
    expect(name().value).toBe("sari");
    expect(onNext).not.toHaveBeenCalled();
});

test.each([
    [429, "rate_limited", "Terlalu banyak percobaan. Tunggu paling lama 15 menit, lalu coba lagi."],
    [0, "no_connection", "Koneksi terputus. Periksa jaringan Anda, lalu coba lagi."],
] as const)("%s %s keeps every field", async (status, code, text) => {
    send.mockRejectedValue(failure(status, code));
    renderForm();
    await fill();
    await userEvent.click(submit());
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain(text);
    expect(alert.querySelector(".lucide-wifi-off") !== null).toBe(code === "no_connection");
    expect(password().value).toBe("rahasia");
    expect(name().value).toBe("sari");
});

test("a second submit is impossible while the first one waits", async () => {
    send.mockReturnValue(new Promise(() => {}));
    renderForm();
    await fill();
    await userEvent.click(submit());
    const waiting = await screen.findByRole<HTMLButtonElement>("button", { name: "Memproses..." });
    expect(waiting.disabled).toBe(true);
});

test("AC56: the help for a forgotten password opens, and no request leaves the page", async () => {
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    renderForm();
    const help = screen.getByRole("button", { name: "Lupa kata sandi?" });
    expect(help.getAttribute("aria-expanded")).toBe("false");
    await userEvent.click(help);
    expect(help.getAttribute("aria-expanded")).toBe("true");
    screen.getByText(
        "Hubungi HR perusahaan Anda. HR akan mengirim tautan lewat WhatsApp untuk membuat kata sandi baru.",
    );
    expect(send).not.toHaveBeenCalled();
    expect(fetch).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
});

test("the alert of the reason goes away when an error shows, and stays away on the next try", async () => {
    send.mockRejectedValueOnce(failure(401, "invalid_credentials")).mockReturnValue(new Promise(() => {}));
    renderForm("ended");
    await fill();
    await userEvent.click(submit());
    await screen.findByRole("alert");
    expect(screen.queryByRole("status")).toBeNull();
    await userEvent.type(password(), "rahasia");
    await userEvent.click(submit());
    await screen.findByRole("button", { name: "Memproses..." });
    expect(screen.queryByRole("status")).toBeNull();
});

test("a refusal marks both fields until one of them changes, and the message stays", async () => {
    send.mockRejectedValue(failure(401, "invalid_credentials"));
    renderForm();
    expect(name().placeholder).toBe("nama@perusahaan.com");
    await fill();
    await userEvent.click(submit());
    await screen.findByRole("alert");
    expect([name(), password()].map((field) => field.getAttribute("aria-invalid"))).toEqual(["true", "true"]);
    await userEvent.type(name(), "x");
    expect([name(), password()].map((field) => field.getAttribute("aria-invalid"))).toEqual(["false", "false"]);
    screen.getByRole("alert");
});

test.each([
    ["name", name],
    ["password", password],
] as const)("DS-A01: both fields name the refusal until the %s changes", async (_, changed) => {
    send.mockRejectedValue(failure(401, "invalid_credentials"));
    renderForm();
    await fill();
    await userEvent.click(submit());
    await waitFor(() => expect(described()).toEqual([REFUSED, REFUSED]));
    expect(screen.getAllByText(REFUSED)).toHaveLength(1);
    await userEvent.type(changed(), "x");
    expect(invalid()).toEqual(["false", "false"]);
    expect(described()).toEqual(["", ""]);
});
