import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { newRecoveryCodesFn } from "../second-factor.functions";
import { NewCodes } from "./new-codes";

vi.mock("../second-factor.functions", () => ({ newRecoveryCodesFn: vi.fn() }));
const send = vi.mocked(newRecoveryCodesFn);
const onDone = vi.fn();
const onCancel = vi.fn();
const CODES = Array.from({ length: 10 }, (_, i) => `AAAAA-BBBBB-CCC0${i}`);

beforeEach(() => vi.clearAllMocks());

function show() {
    const queryClient = new QueryClient();
    render(
        <QueryClientProvider client={queryClient}>
            <NewCodes appName="HRIS" onDone={onDone} onCancel={onCancel} />
        </QueryClientProvider>,
    );
    return queryClient;
}

const code = () => screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
const button = (name: string) => screen.getByRole("button", { name });
async function submit() {
    await userEvent.type(code(), "123456");
    await userEvent.click(button("Buat Kode Baru"));
}

test("AC58: the form says what happens to the old codes, posts, and Batal leaves", async () => {
    show();
    const title = screen.getByRole("heading", { level: 1, name: "Kode Cadangan" });
    expect(document.activeElement).toBe(title); // DS-A07
    screen.getByText("Buat sepuluh kode baru jika kode lama hilang atau hampir habis. Kode lama tidak berlaku lagi.");
    expect(code().autocomplete).toBe("one-time-code");
    expect(button("Buat Kode Baru").closest("form")?.getAttribute("method")).toBe("post");
    await userEvent.click(button("Batal"));
    expect(onCancel).toHaveBeenCalled();
    expect(send).not.toHaveBeenCalled();
});

test("AC58, AC46: a right code shows the new codes in the view of the setup, in no cache", async () => {
    send.mockResolvedValue({ recovery_codes: CODES });
    const queryClient = show();
    await submit();
    await screen.findByRole("heading", { name: "Simpan Kode Cadangan" });
    expect(send.mock.calls[0]?.[0]).toEqual({ data: { code: "123456" } });
    expect(screen.getAllByRole("listitem")).toHaveLength(10);
    expect(
        JSON.stringify(
            queryClient
                .getMutationCache()
                .getAll()
                .map((one) => one.state),
        ),
    ).not.toContain(CODES[0]);
    await userEvent.click(screen.getByRole("checkbox"));
    await userEvent.click(button("Lanjut"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
});

test("AC58: a 422 at code shows its text at the field", async () => {
    send.mockRejectedValue(
        new AppError({
            status: 422,
            code: "validation_failed",
            message: ERROR_TEXT.validation_failed,
            details: [{ path: "code", code: "invalid", message: "wrong" }],
            requestId: "",
        }),
    );
    show();
    await submit();
    await screen.findByText(
        "Kode tidak sesuai atau sudah dipakai. Tunggu kode berikutnya di aplikasi autentikator, lalu coba lagi.",
    );
    expect(code().getAttribute("aria-invalid")).toBe("true");
    expect(screen.queryByRole("alert")).toBeNull();
});

test.each([
    [429, "rate_limited"],
    [503, "unavailable"],
] as const)("AC58: a %s shows a form message and the form stays for the next code", async (status, errorCode) => {
    send.mockRejectedValue(
        new AppError({ status, code: errorCode, message: ERROR_TEXT[errorCode], details: [], requestId: "" }),
    );
    show();
    await submit();
    expect((await screen.findByRole("alert")).textContent).toContain(ERROR_TEXT[errorCode]);
    expect(code().value).toBe("123456");
    expect(send).toHaveBeenCalledTimes(1);
});
