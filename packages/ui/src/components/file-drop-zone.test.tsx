import { createEvent, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { FileDropZone, type FileDropZoneProps } from "./file-drop-zone";

type Extra = Partial<Omit<FileDropZoneProps, "file">>;

function Zone({ onFileChange, ...props }: Extra) {
    const [file, setFile] = useState<File | null>(null);
    return (
        <>
            <p>Di luar kotak</p>
            <FileDropZone
                label="Daftar Barang"
                accept=".txt,application/pdf,image/*"
                maxBytes={2048}
                {...props}
                file={file}
                onFileChange={(next) => {
                    setFile(next);
                    onFileChange?.(next);
                }}
            />
        </>
    );
}

const file = (name = "contoh.txt", bytes = 10, type = "text/plain") =>
    new File([new Uint8Array(bytes)], name, { type });
const zone = () => screen.getByRole("group", { name: "Daftar Barang" });
const input = () => zone().querySelector('input[type="file"]') as HTMLInputElement; // reason: it has no role
const files = (...list: File[]) => ({ dataTransfer: { types: ["Files"], files: list, dropEffect: "copy" } });
const drop = (...list: File[]) => fireEvent.drop(screen.getByTestId("drop-target"), files(...list));

describe("FileDropZone", () => {
    it("is a named group with a button, the help, and one real file input", () => {
        render(<Zone help="Paling besar 2 KB." />);
        expect(input().accept).toBe(".txt,application/pdf,image/*");
        expect(input().multiple).toBe(false);
        expect(input().getAttribute("aria-label")).toBe("Daftar Barang");
        const button = screen.getByRole("button", { name: "Pilih Berkas" });
        const described = (button.getAttribute("aria-describedby") ?? "").split(" ");
        expect(described.map((id) => document.getElementById(id)?.textContent)).toContain("Paling besar 2 KB.");
    });

    it.each(["{Enter}", " "])("opens the file choice once with the key %j", async (key) => {
        const user = userEvent.setup();
        render(<Zone />);
        const open = vi.spyOn(input(), "click");
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Pilih Berkas" }));
        await user.keyboard(key);
        expect(open).toHaveBeenCalledTimes(1);
    });

    // The press on the area around the button is layout: the browser run proves it.
    it("opens the file choice once with a press on the button", async () => {
        const user = userEvent.setup();
        render(<Zone />);
        const open = vi.spyOn(input(), "click");
        await user.click(screen.getByRole("button", { name: "Pilih Berkas" }));
        expect(open).toHaveBeenCalledTimes(1);
    });

    it("shows the name and the size of a chosen file, and offers a change", async () => {
        const user = userEvent.setup();
        const onFileChange = vi.fn();
        render(<Zone onFileChange={onFileChange} />);
        const chosen = file("barang.txt", 1536);
        await user.upload(input(), chosen);
        expect(onFileChange).toHaveBeenCalledExactlyOnceWith(chosen);
        expect(screen.getByRole("status").textContent).toBe("barang.txt1,5 KB");
        const open = vi.spyOn(input(), "click");
        await user.click(screen.getByRole("button", { name: "Ganti Berkas" }));
        expect(open).toHaveBeenCalledTimes(1);
        // The same name again is a new choice, for example after the file was corrected.
        await user.upload(input(), file("barang.txt", 20));
        expect(onFileChange).toHaveBeenCalledTimes(2);
        expect(screen.getByRole("status").textContent).toBe("barang.txt20 byte");
    });

    it.each([
        ["BARANG.TXT", "application/octet-stream"],
        ["tanpa-akhiran", "application/pdf"],
        ["gambar", "image/png"],
    ])("takes a dropped file %s of the type %s", (name, type) => {
        const onFileChange = vi.fn();
        render(<Zone onFileChange={onFileChange} />);
        drop(file(name, 10, type));
        expect(onFileChange).toHaveBeenCalledTimes(1);
        expect(screen.queryByRole("alert")).toBeNull();
    });

    it.each([
        ["a wrong kind", [file("barang.zip", 10, "application/zip")], "Jenis berkas ini tidak didukung."],
        ["two files", [file("a.txt"), file("b.txt")], "Pilih satu berkas saja."],
        ["a file above the limit", [file("a.txt", 2049)], "Berkas terlalu besar."],
    ])("refuses %s, takes the earlier file away, and says why", (_case, dropped, message) => {
        const onFileChange = vi.fn();
        render(<Zone onFileChange={onFileChange} />);
        drop(file("lama.txt", 2048)); // exactly the limit passes
        drop(...dropped);
        expect(onFileChange).toHaveBeenLastCalledWith(null);
        expect(screen.getByRole("status").textContent).toBe("");
        expect(screen.getByText("Tarik berkas ke sini atau pilih berkas")).toBeDefined();
        expect(screen.getByRole("alert").textContent).toBe(message);
        const button = screen.getByRole("button", { name: "Pilih Berkas" });
        const described = (button.getAttribute("aria-describedby") ?? "").split(" ");
        expect(described.map((id) => document.getElementById(id)?.textContent)).toContain(message);
        drop(file("baru.txt"));
        expect(screen.queryByRole("alert")).toBeNull();
    });

    it("shows the messages that the caller sets", async () => {
        const user = userEvent.setup({ applyAccept: false });
        render(<Zone messages={{ kind: "Bukan daftar.", several: "Satu saja.", tooLarge: "Lebih dari 2 KB." }} />);
        await user.upload(input(), file("a.zip", 10, "application/zip"));
        expect(screen.getByRole("alert").textContent).toBe("Bukan daftar.");
        drop(file("a.txt"), file("b.txt"));
        expect(screen.getByRole("alert").textContent).toBe("Satu saja.");
        await user.upload(input(), file("a.txt", 3000));
        expect(screen.getByRole("alert").textContent).toBe("Lebih dari 2 KB.");
    });

    it("shows the error of the caller", () => {
        render(<Zone error="Berkas rusak di baris 7." />);
        expect(screen.getByRole("alert").textContent).toBe("Berkas rusak di baris 7.");
    });

    it.each([
        ["busy", { busy: true }, "true"],
        ["disabled", { disabled: true }, null],
    ])("takes no file while it is %s", async (_state, props, ariaBusy) => {
        const user = userEvent.setup();
        const onFileChange = vi.fn();
        render(<Zone {...props} onFileChange={onFileChange} />);
        expect(screen.getByRole<HTMLButtonElement>("button", { name: "Pilih Berkas" }).disabled).toBe(true);
        expect(input().disabled).toBe(true);
        expect(zone().getAttribute("aria-busy")).toBe(ariaBusy);
        const open = vi.spyOn(input(), "click");
        await user.click(screen.getByRole("button", { name: "Pilih Berkas" }));
        expect(open).not.toHaveBeenCalled();
        const event = createEvent.drop(screen.getByTestId("drop-target"), files(file()));
        fireEvent(screen.getByTestId("drop-target"), event);
        expect(event.defaultPrevented).toBe(true); // the tab must not open it
        expect(onFileChange).not.toHaveBeenCalled();
    });

    it("stops a file that is dropped beside it, so the tab does not open it", () => {
        const view = render(<Zone />);
        const beside = screen.getByText("Di luar kotak");
        const over = createEvent.dragOver(beside, files(file()));
        fireEvent(beside, over);
        const dropped = createEvent.drop(beside, files(file()));
        fireEvent(beside, dropped);
        expect([over.defaultPrevented, dropped.defaultPrevented]).toEqual([true, true]);
        expect((over as DragEvent).dataTransfer?.dropEffect).toBe("none");
        expect(screen.queryByRole("status")?.textContent).toBe("");
        view.unmount();
        const after = createEvent.drop(document.body, files(file()));
        fireEvent(document.body, after);
        expect(after.defaultPrevented).toBe(false);
    });

    it("leaves a drag of text or of a table column alone", () => {
        render(<Zone />);
        const beside = screen.getByText("Di luar kotak");
        const dropped = createEvent.drop(beside, { dataTransfer: { types: ["text/plain"], files: [] } });
        fireEvent(beside, dropped);
        expect(dropped.defaultPrevented).toBe(false);
    });
});
