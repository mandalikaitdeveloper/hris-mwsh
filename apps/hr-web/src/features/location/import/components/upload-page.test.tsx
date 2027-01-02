import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../../test/mock-api";
import { failure, renderScreen } from "../../../../../test/screen";
import { COLUMN, IMPORT, importOf } from "../fake-api";
import * as functions from "../import.functions";
import { UploadPage } from "./upload-page";

vi.mock("../import.functions");
const server = vi.mocked(functions);
const own = company(COMPANY);
const csv = () => new File(["Kode\r\n"], "berkas.csv", { type: "text/csv" });
const detail = (code: string, path = "file") =>
    failure({ status: 422, code: "validation_failed", details: [{ path, code, message: "x" }] });
const saved: { name: string }[] = [];

beforeEach(() => {
    vi.resetAllMocks();
    saved.length = 0;
    vi.stubGlobal("URL", Object.assign(URL, { createObjectURL: () => "blob:x", revokeObjectURL: () => {} }));
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
        saved.push({ name: this.download });
    });
    for (const list of [server.listImportColumnsFn, server.listGroupImportColumnsFn]) list.mockResolvedValue([COLUMN]);
    for (const upload of [server.uploadImportFn, server.uploadGroupImportFn]) upload.mockResolvedValue(importOf());
    for (const template of [server.downloadImportTemplateFn, server.downloadGroupImportTemplateFn])
        template.mockResolvedValue(new Response("Kode\r\n"));
});
afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});

async function open(context: ActiveContext = own) {
    const onUploaded = vi.fn();
    const inGroup = context.kind === "group";
    const view = await renderScreen(
        inGroup ? "/group/organization" : `/c/${COMPANY}/organization`,
        () => <UploadPage context={context} onUploaded={onUploaded} />,
        [inGroup ? "location_setup:import" : "location:import"],
    );
    return { ...view, onUploaded, user: userEvent.setup() };
}
const choose = (user: ReturnType<typeof userEvent.setup>, file = csv()) =>
    user.upload(screen.getByLabelText("Berkas CSV", { selector: "input" }), file);
const check = () => screen.getByRole("button", { name: /Periksa Berkas|Memeriksa berkas/ });

test("step 1 of the Company mode: title, hint, template text, limits, help, and the columns (AC22)", async () => {
    await open();
    expect(screen.getByRole("heading", { level: 1, name: "Impor Lokasi" })).toBeDefined();
    expect(screen.getByText("Tambah atau perbarui banyak Lokasi dari satu berkas CSV.")).toBeDefined();
    expect(screen.getByText("Template ini untuk Perusahaan PT Contoh Satu.")).toBeDefined();
    expect(screen.getByText("CSV, paling besar 1 MB dan 500 baris.")).toBeDefined();
    expect(screen.getByText("Di Excel, pilih Simpan Sebagai, lalu CSV UTF-8.")).toBeDefined();
    expect(await screen.findByRole("cell", { name: "JKT-01" })).toBeDefined();
    expect(screen.getByRole("cell", { name: "Paling banyak 20 karakter." })).toBeDefined();
    const steps = screen.getByRole("list", { name: "Langkah impor" });
    expect(steps.querySelector('[aria-current="step"]')?.textContent).toBe("1Unggah");
    expect(screen.getByRole("link", { name: "Kembali" })).toBeDefined();
});

test("the Group mode says that one file holds several Companies", async () => {
    await open(group);
    expect(screen.getByText("Satu berkas dapat berisi beberapa Perusahaan.", { exact: false })).toBeDefined();
    expect(screen.getByText("Template ini untuk mode Grup. Isi Kode Perusahaan di setiap baris.")).toBeDefined();
    await waitFor(() => expect(server.listGroupImportColumnsFn).toHaveBeenCalled());
    expect(server.listImportColumnsFn).not.toHaveBeenCalled();
});

test("Unduh Template saves the file with a fixed name", async () => {
    const { user } = await open();
    await user.click(screen.getByRole("button", { name: "Unduh Template" }));
    await waitFor(() => expect(saved).toEqual([{ name: "template-lokasi.csv" }]));
    expect(server.downloadImportTemplateFn).toHaveBeenCalledOnce();
});

test("a failed download says why", async () => {
    server.downloadImportTemplateFn.mockRejectedValue(
        failure({ status: 403, code: "permission_denied", message: "Tidak boleh." }),
    );
    const { user } = await open();
    await user.click(screen.getByRole("button", { name: "Unduh Template" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Tidak boleh.");
});

test("Periksa Berkas waits for a file, sends it once, and opens the run", async () => {
    let finish!: (value: ReturnType<typeof importOf>) => void;
    server.uploadImportFn.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    const { user, onUploaded } = await open();
    expect(check().hasAttribute("disabled")).toBe(true);
    await choose(user);
    await user.dblClick(check());
    expect(server.uploadImportFn).toHaveBeenCalledOnce();
    expect(check().textContent).toBe("Memeriksa berkas...");
    const sent = server.uploadImportFn.mock.calls[0]?.[0] as { data: FormData };
    expect((sent.data.get("file") as File).name).toBe("berkas.csv");
    expect(JSON.parse(String(sent.data.get("context")))).toEqual(own);
    finish(importOf());
    await waitFor(() => expect(onUploaded).toHaveBeenCalledWith(IMPORT));
});

test("the Group mode uploads through its own function", async () => {
    const { user } = await open(group);
    await choose(user);
    await user.click(check());
    expect(server.uploadGroupImportFn).toHaveBeenCalledOnce();
    expect(server.uploadImportFn).not.toHaveBeenCalled();
});

test("a wrong file shows its reason, keeps the file, and a new file clears the reason", async () => {
    server.uploadImportFn.mockRejectedValue(detail("column_missing", "Kecamatan"));
    const { user, onUploaded } = await open();
    await choose(user);
    await user.click(check());
    expect((await screen.findByRole("alert")).textContent).toBe("Kolom Kecamatan tidak ada.");
    expect(screen.getByText("berkas.csv")).toBeDefined();
    await choose(user, new File(["x"], "lain.csv", { type: "text/csv" }));
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
    expect(onUploaded).not.toHaveBeenCalled();
});

test("a file above 1 MB is refused before any call", async () => {
    await open();
    const input = screen.getByLabelText("Berkas CSV", { selector: "input" });
    fireEvent.change(input, { target: { files: [new File(["a".repeat(1024 * 1024 + 1)], "besar.csv")] } });
    expect((await screen.findByRole("alert")).textContent).toBe("Berkas lebih besar dari 1 MB.");
    expect(check().hasAttribute("disabled")).toBe(true);
});

test("a refused choice takes the earlier file and the reason of the server away", async () => {
    server.uploadImportFn.mockRejectedValue(detail("column_missing", "Kecamatan"));
    const { user } = await open();
    await choose(user);
    await user.click(check());
    await screen.findByRole("alert");
    const input = screen.getByLabelText("Berkas CSV", { selector: "input" });
    fireEvent.change(input, { target: { files: [new File(["a".repeat(1024 * 1024 + 1)], "besar.csv")] } });
    await waitFor(() => expect(screen.queryByText("berkas.csv")).toBeNull());
    expect(screen.getByRole("alert").textContent).toBe("Berkas lebih besar dari 1 MB.");
    expect(check().hasAttribute("disabled")).toBe(true);
    expect(screen.getByRole("button", { name: "Pilih Berkas" })).toBeDefined();
});

test("a late answer moves nobody who left the page", async () => {
    let finish!: (value: ReturnType<typeof importOf>) => void;
    server.uploadImportFn.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    const { user, onUploaded, unmount } = await open();
    await choose(user);
    await user.click(check());
    unmount();
    finish(importOf());
    await new Promise((resolve) => setTimeout(resolve));
    expect(onUploaded).not.toHaveBeenCalled();
});
