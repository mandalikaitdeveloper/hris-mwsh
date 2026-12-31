import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { StrictMode } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { confirmFactorFn, setUpFactorFn } from "../second-factor.functions";
import { startOverFn } from "../sign-in.functions";
import { SetupFlow } from "./setup-flow";

vi.mock("../second-factor.functions", () => ({ setUpFactorFn: vi.fn(), confirmFactorFn: vi.fn() }));
vi.mock("../sign-in.functions", () => ({ startOverFn: vi.fn() }));
const setUp = vi.mocked(setUpFactorFn);
const confirm = vi.mocked(confirmFactorFn);
const startOver = vi.mocked(startOverFn);
const onDone = vi.fn();
const onRestart = vi.fn();
const onStartOver = vi.fn();

const SECRET = "JBSWY3DPEHPK3PXP";
const URL_ = `otpauth://totp/HRIS:sari?secret=${SECRET}`;
const CODES = Array.from({ length: 10 }, (_, i) => `AAAAA-BBBBB-CCC0${i}`);
const scan = (otpauth_url = URL_) => ({ next: "scan" as const, secret: SECRET, otpauth_url });

beforeEach(() => {
    vi.clearAllMocks();
    setUp.mockResolvedValue(scan());
    confirm.mockResolvedValue({ next: "codes", recovery_codes: CODES });
});

const failure = (status: number, code: keyof typeof ERROR_TEXT) =>
    new AppError({ status, code, message: ERROR_TEXT[code], details: [], requestId: "" });

function renderFlow({ needsPassword = false, strict = false } = {}) {
    const queryClient = new QueryClient();
    const flow = () => (
        <QueryClientProvider client={queryClient}>
            <SetupFlow
                appName="HRIS"
                needsPassword={needsPassword}
                onDone={onDone}
                onRestart={onRestart}
                onStartOver={onStartOver}
            />
        </QueryClientProvider>
    );
    const view = render(flow(), { wrapper: strict ? StrictMode : undefined });
    return { queryClient, rerender: () => view.rerender(flow()), view };
}

const code = () => screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
const button = (name: string) => screen.getByRole("button", { name });
const ready = () => screen.findByRole("img");

async function sendCode() {
    await ready();
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Lanjut"));
}

test("the secret is asked once, in strict mode and after a second render", async () => {
    const { rerender } = renderFlow({ strict: true });
    await ready();
    rerender();
    expect(setUp).toHaveBeenCalledTimes(1);
});

test("the QR is one SVG path with a text alternative, beside the key in groups of four and the steps", async () => {
    renderFlow();
    const qr = await ready();
    expect(qr.tagName.toLowerCase()).toBe("svg");
    expect(qr.querySelectorAll("path")).toHaveLength(1);
    expect(qr.querySelector("path")?.getAttribute("d")).toMatch(/^M4 4h1v1h-1z/); // quiet zone of 4
    const labelled = document.getElementById(qr.getAttribute("aria-labelledby") ?? "");
    expect(labelled?.textContent).toBe("Pindai kode QR ini dengan aplikasi itu.");
    // A line breaks between the groups only, never inside one.
    const key = document.querySelector("code") as HTMLElement; // reason: the only code element
    expect(key.textContent).toBe("JBSW Y3DP EHPK 3PXP");
    expect([...key.children].map((group) => group.textContent)).toEqual(["JBSW", "Y3DP", "EHPK", "3PXP"]);
    expect([...key.children].every((group) => group.className.includes("whitespace-nowrap"))).toBe(true);
    expect(key.className).not.toContain("break-all");
    screen.getByText("Tidak dapat memindai? Ketik kunci ini di aplikasi autentikator.");
    screen.getByText(
        "Aplikasi HR menyimpan data pribadi karyawan. Karena itu setiap akun memakai kode tambahan dari HP.",
    );
    expect(screen.getByRole("link", { name: "Buka Aplikasi Autentikator" }).getAttribute("href")).toBe(URL_);
    expect(screen.queryByLabelText("Kata Sandi")).toBeNull();
});

test("an address of another scheme gives no link (FS03)", async () => {
    setUp.mockResolvedValue(scan("javascript:alert(1)"));
    renderFlow();
    await ready();
    expect(screen.queryByRole("link")).toBeNull();
});

test("AC6: the password shows when the challenge needs it, and goes with the code", async () => {
    renderFlow({ needsPassword: true });
    await ready();
    await userEvent.type(screen.getByLabelText("Kata Sandi"), "rahasia");
    await sendCode();
    await screen.findByText(CODES[0] as string);
    expect(confirm.mock.calls[0]?.[0]).toEqual({ data: { code: "123456", password: "rahasia" } });
});

test("AC46: after the first code the codes stay on the screen; nothing leaves before Lanjut", async () => {
    const reload = vi.spyOn(window.location, "reload").mockImplementation(() => {});
    const other = new BroadcastChannel("hris-hr");
    const heard = new Promise((resolve) => other.addEventListener("message", ({ data }) => resolve(data)));
    const { rerender } = renderFlow();
    await sendCode();
    screen.getByRole("heading", { name: "Simpan Kode Cadangan" });
    expect(await heard).toEqual({ account: "", keys: [] });
    rerender();
    for (const one of CODES) screen.getByText(one);
    expect(setUp).toHaveBeenCalledTimes(1);
    expect(onDone).not.toHaveBeenCalled();
    expect(onRestart).not.toHaveBeenCalled();
    expect(reload).not.toHaveBeenCalled();
    other.close();
    reload.mockRestore();
});

test("AC46: the secret and the codes are in no query or mutation cache and in no store", async () => {
    const { queryClient } = renderFlow();
    const cached = () =>
        JSON.stringify([
            queryClient
                .getQueryCache()
                .getAll()
                .map((query) => query.state),
            queryClient
                .getMutationCache()
                .getAll()
                .map((mutation) => mutation.state),
        ]);
    const stored = vi.spyOn(Storage.prototype, "setItem");
    await ready();
    expect(cached()).not.toContain(SECRET);
    await sendCode();
    await screen.findByText(CODES[0] as string);
    expect(cached()).not.toContain(CODES[0]);
    expect(stored).not.toHaveBeenCalled();
    stored.mockRestore();
});

test("a wrong code shows the text of the code page and empties the password only", async () => {
    confirm.mockRejectedValue(failure(401, "invalid_credentials"));
    renderFlow({ needsPassword: true });
    await ready();
    await userEvent.type(screen.getByLabelText("Kata Sandi"), "rahasia");
    await sendCode();
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Isian tidak sesuai. Coba lagi dengan kode terbaru, atau pilih Masuk dari Awal.",
    );
    expect(screen.getByLabelText<HTMLInputElement>("Kata Sandi").value).toBe("");
    expect(code().value).toBe("123456");
});

test.each([
    [503, "unavailable"],
    [0, "no_connection"],
] as const)("a lost answer of the setup (%s) says so and offers only a new start", async (status, errorCode) => {
    confirm.mockRejectedValue(failure(status, errorCode));
    startOver.mockResolvedValue(undefined);
    renderFlow();
    await sendCode();
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Koneksi terputus sebelum pemasangan terkonfirmasi. Masuk lagi dengan kata sandi Anda. Jika aplikasi meminta kode verifikasi, pemasangan sudah berhasil. Buat kode cadangan dari menu akun.",
    );
    expect(screen.queryByRole("button", { name: "Lanjut" })).toBeNull();
    expect(screen.queryByRole("img")).toBeNull();
    expect(confirm).toHaveBeenCalledTimes(1);
    await userEvent.click(button("Masuk dari Awal"));
    await waitFor(() => expect(onStartOver).toHaveBeenCalled());
});

test("a 429 of the first code keeps the form", async () => {
    confirm.mockRejectedValue(failure(429, "rate_limited"));
    renderFlow();
    await sendCode();
    expect((await screen.findByRole("alert")).textContent).toBe(ERROR_TEXT.rate_limited);
    button("Lanjut");
});

test.each([
    ["the server has none", () => setUp.mockResolvedValue({ next: "restart" })],
    ["the API ended it", () => setUp.mockRejectedValue(failure(401, "invalid_credentials"))],
])("without a started sign-in the page starts again: %s", async (_name, arrange) => {
    arrange();
    renderFlow({ strict: true });
    await waitFor(() => expect(onRestart).toHaveBeenCalledTimes(1));
});

test("a setup that fails shows its error and a new start, in strict mode too", async () => {
    setUp.mockRejectedValue(failure(429, "rate_limited"));
    renderFlow({ strict: true });
    expect((await screen.findByRole("alert")).textContent).toBe(ERROR_TEXT.rate_limited);
    button("Masuk dari Awal");
    expect(screen.queryByRole("button", { name: "Lanjut" })).toBeNull();
});

test("Salin of the key copies it and says so; a refused clipboard gives the text beside the button", async () => {
    const user = userEvent.setup();
    renderFlow();
    await ready();
    await user.click(button("Salin"));
    expect(await navigator.clipboard.readText()).toBe(SECRET);
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"));
    await user.click(button("Salin"));
    await screen.findByText("Teks belum tersalin. Pilih teksnya, lalu salin sendiri.");
});

test("AC46: leaving the page drops the codes: a new page asks for a new secret", async () => {
    const { view } = renderFlow();
    await sendCode();
    view.unmount();
    renderFlow();
    await ready();
    expect(screen.queryByText(CODES[0] as string)).toBeNull();
    expect(setUp).toHaveBeenCalledTimes(2);
});
