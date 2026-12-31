import { Toaster } from "@hris/ui/toaster";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { toast } from "sonner";
import { afterEach, expect, test, vi } from "vitest";
import { RecoveryCodes } from "./recovery-codes";

const CODES = Array.from({ length: 10 }, (_, i) => `AAAAA-BBBBB-CCC0${i}`);
const onDone = vi.fn();

afterEach(() => {
    vi.clearAllMocks();
    vi.restoreAllMocks();
});

function show() {
    return render(
        <>
            <RecoveryCodes appName="HRIS" codes={CODES} onDone={onDone} />
            <Toaster />
        </>,
    );
}

const button = (name: string) => screen.getByRole("button", { name });
const box = () => screen.getByRole("checkbox", { name: "Saya sudah menyimpan kode ini" });
/** Whether the browser would ask before it closes or reloads the page. */
const asks = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));

test("AC46: the ten codes, their text, and the three buttons", () => {
    show();
    expect(screen.getAllByRole("listitem").map((item) => item.textContent)).toEqual(CODES);
    screen.getByText(
        "Pakai kode ini untuk masuk jika HP Anda hilang. Setiap kode hanya berlaku satu kali. Kode ini tidak akan tampil lagi.",
    );
    for (const name of ["Salin", "Unduh", "Lanjut"]) button(name);
});

test("AC46: Lanjut without the tick shows a message at the box; with it the page goes on", async () => {
    show();
    await userEvent.click(button("Lanjut"));
    await screen.findByText("Simpan kodenya, lalu centang kotak ini.");
    expect(box().getAttribute("aria-invalid")).toBe("true");
    expect(onDone).not.toHaveBeenCalled();
    await userEvent.click(box());
    await userEvent.click(button("Lanjut"));
    await vi.waitFor(() => expect(onDone).toHaveBeenCalledTimes(1));
});

test("the browser asks before it leaves only while the box is not ticked", async () => {
    const view = show();
    expect(asks()).toBe(true);
    await userEvent.click(box());
    expect(asks()).toBe(false);
    await userEvent.click(box());
    expect(asks()).toBe(true);
    view.unmount();
    expect(asks()).toBe(false);
});

test("Salin copies the codes, one a line, and says so", async () => {
    const user = userEvent.setup();
    show();
    await user.click(button("Salin"));
    expect(await navigator.clipboard.readText()).toBe(CODES.join("\n"));
    await screen.findByText("Kode cadangan disalin");
});

test("a refused clipboard gives the text beside the button, not a toast", async () => {
    const user = userEvent.setup();
    show();
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"));
    // The toasts of sonner outlive a test, so the call is what counts.
    const success = vi.spyOn(toast, "success");
    await user.click(button("Salin"));
    await screen.findByText("Teks belum tersalin. Pilih teksnya, lalu salin sendiri.");
    expect(success).not.toHaveBeenCalled();
});

test("Unduh makes a text file: the name of the app, the ten codes, one line of help", async () => {
    let file: Blob | undefined;
    vi.spyOn(URL, "createObjectURL").mockImplementation((blob) => {
        file = blob as Blob;
        return "blob:codes";
    });
    const revoke = vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});
    const names: string[] = [];
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
        names.push(this.download);
    });
    show();
    await userEvent.click(button("Unduh"));
    expect(names).toEqual(["kode-cadangan.txt"]);
    expect(await file?.text()).toBe(
        [
            "HRIS",
            ...CODES,
            "Pakai kode ini untuk masuk jika HP Anda hilang. Setiap kode hanya berlaku satu kali.",
            "",
        ].join("\n"),
    );
    expect(revoke).toHaveBeenCalledWith("blob:codes");
});
