import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { onlineManager, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createRouterContext } from "#/lib/router-context";
import { signInFn } from "../sign-in.functions";
import { SignInForm } from "./sign-in-form";

vi.mock("../sign-in.functions", () => ({ signInFn: vi.fn() }));
const send = vi.mocked(signInFn);
const onSignedIn = vi.fn();

beforeEach(() => vi.clearAllMocks());
afterEach(() => onlineManager.setOnline(true));

const failure = (status: number, code: keyof typeof ERROR_TEXT) =>
    new AppError({ status, code, message: ERROR_TEXT[code], details: [], requestId: "" });

function renderForm(reason?: "ended" | "switch") {
    const { queryClient } = createRouterContext(); // the client of the app: its mutation defaults are under test
    queryClient.setQueryData(["old"], 1);
    render(
        <QueryClientProvider client={queryClient}>
            <SignInForm reason={reason} onSignedIn={onSignedIn} />
        </QueryClientProvider>,
    );
    return queryClient;
}

const name = () => screen.getByLabelText<HTMLInputElement>("Email atau Nama Pengguna");
const password = () => screen.getByLabelText<HTMLInputElement>("Kata Sandi");
const submit = () => screen.getByRole("button", { name: "Masuk" });

async function fill() {
    await userEvent.type(name(), "budi");
    await userEvent.type(password(), "rahasia");
}

test("the fields tell the browser what they are (FF09), the form posts, and each target is 44px (DS-EMP03)", () => {
    renderForm();
    expect(name().autocomplete).toBe("username");
    expect(password().autocomplete).toBe("current-password");
    expect(submit().closest("form")?.getAttribute("method")).toBe("post");
    expect(submit().className).toContain("min-h-(--control-touch)");
    expect(name().className).toContain("min-h-(--control-touch)");
    expect(screen.getByRole("button", { name: "Lupa kata sandi?" }).className).toContain("min-h-(--control-touch)");
});

test.each([
    ["ended", "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan."],
    ["switch", "Aplikasi ini belum dapat dibuka dari sana. Masuk di sini untuk melanjutkan."],
] as const)("the reason %s shows its alert", (reason, text) => {
    renderForm(reason);
    expect(screen.getByRole("status").textContent).toBe(text);
});

test("the alert of the reason goes away when a new error shows", async () => {
    send.mockRejectedValue(failure(401, "invalid_credentials"));
    renderForm("ended");
    await fill();
    await userEvent.click(submit());
    await screen.findByRole("alert");
    expect(screen.queryByRole("status")).toBeNull();
});

test("empty fields show their messages and send nothing (FF01)", async () => {
    renderForm();
    await userEvent.click(submit());
    await screen.findByText("Isi email atau nama pengguna Anda.");
    screen.getByText("Isi kata sandi Anda.");
    expect(send).not.toHaveBeenCalled();
});

test("AB16: a sign-in clears the cache, tells the other tabs, and hands over", async () => {
    send.mockResolvedValue(undefined);
    const other = new BroadcastChannel("hris-employee");
    const heard = new Promise((resolve) => other.addEventListener("message", ({ data }) => resolve(data)));
    const queryClient = renderForm();
    await fill();
    await userEvent.click(submit());
    await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { name: "budi", password: "rahasia" } });
    expect(queryClient.getQueryData(["old"])).toBeUndefined();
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
    expect(name().value).toBe("budi");
    expect(onSignedIn).not.toHaveBeenCalled();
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
    expect(name().value).toBe("budi");
});

test("DS-EMP05: without a network the form still sends, and answers with the text", async () => {
    onlineManager.setOnline(false);
    send.mockRejectedValue(failure(0, "no_connection"));
    renderForm();
    await fill();
    await userEvent.click(submit());
    expect((await screen.findByRole("alert")).textContent).toContain(ERROR_TEXT.no_connection);
    expect(send).toHaveBeenCalledOnce();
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
    const answer = screen.getByText(
        "Hubungi HR perusahaan Anda. HR akan mengirim tautan lewat WhatsApp untuk membuat kata sandi baru.",
    );
    expect(help.getAttribute("aria-expanded")).toBe("false");
    expect(answer.hidden).toBe(true);
    await userEvent.click(help);
    expect(help.getAttribute("aria-expanded")).toBe("true");
    expect(answer.hidden).toBe(false);
    expect(send).not.toHaveBeenCalled();
    expect(fetch).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
});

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

test("a refused sign-in marks both fields until one changes", async () => {
    send.mockRejectedValue(failure(401, "invalid_credentials"));
    renderForm();
    expect(name().placeholder).toBe("nama@perusahaan.com");
    await fill();
    await userEvent.click(submit());
    await waitFor(() => expect(invalid()).toEqual(["true", "true"]));
    await userEvent.type(password(), "a");
    expect(invalid()).toEqual(["false", "false"]);
});

test("another failure marks no field", async () => {
    send.mockRejectedValue(failure(429, "rate_limited"));
    renderForm();
    await fill();
    await userEvent.click(submit());
    await screen.findByRole("alert");
    expect(invalid()).toEqual(["false", "false"]);
    expect(described()).toEqual(["", ""]);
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
