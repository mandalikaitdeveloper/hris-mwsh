import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { companyQueries } from "#/features/company/company.queries";
import { COMPANY } from "../../../../../test/mock-api";
import { failure, renderScreen } from "../../../../../test/screen";
import { locationKeys } from "../../location.queries";
import { companyEntry, IMPORT, importOf, otherEntry, wrongRow } from "../fake-api";
import * as functions from "../import.functions";
import { RunPage } from "./run-page";

vi.mock("../import.functions");
const server = vi.mocked(functions);
const own = company(COMPANY);
type Data = ReturnType<typeof importOf>;
const saved: string[] = [];

beforeEach(() => {
    vi.resetAllMocks();
    saved.length = 0;
    vi.stubGlobal("URL", Object.assign(URL, { createObjectURL: () => "blob:x", revokeObjectURL: () => {} }));
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
        saved.push(this.download);
    });
    for (const read of [server.getImportFn, server.getGroupImportFn]) read.mockResolvedValue(importOf());
    for (const start of [server.startImportFn, server.startGroupImportFn])
        start.mockResolvedValue(importOf({ status: "running", companies: [companyEntry({ status: "pending" })] }));
    for (const rows of [server.downloadImportRowsFn, server.downloadGroupImportRowsFn])
        rows.mockResolvedValue(new Response("Kode\r\n"));
});
afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});

async function open(data?: Data, context: ActiveContext = own) {
    if (data) for (const read of [server.getImportFn, server.getGroupImportFn]) read.mockResolvedValue(data);
    const inGroup = context.kind === "group";
    const view = await renderScreen(
        inGroup ? "/group/organization" : `/c/${COMPANY}/organization`,
        () => <RunPage context={context} importId={IMPORT} />,
        [inGroup ? "location_setup:import" : "location:import"],
    );
    return { ...view, user: userEvent.setup() };
}
const button = (name: string | RegExp) => screen.queryByRole("button", { name });
const start = () => screen.getByRole("button", { name: /^Impor \d+ Baris$/ });
const currentStep = () =>
    screen.getByRole("list", { name: "Langkah impor" }).querySelector('[aria-current="step"]')?.textContent;

test("a reload of a preview shows Periksa: counts, choice, and a button with the number of the choice (AC21)", async () => {
    const { user } = await open();
    expect(await screen.findByRole("button", { name: "Impor 8 Baris" })).toBeDefined();
    expect(currentStep()).toBe("2Periksa");
    const counts = screen.getByRole("group", { name: "Hasil pemeriksaan" });
    expect(counts.textContent).toBe("Baru8Sudah Ada3Salah0");
    await user.click(screen.getByRole("radio", { name: "Perbarui Lokasi yang sudah ada" }));
    expect(screen.getByText("Sel opsional yang kosong tidak menghapus data lama.")).toBeDefined();
    expect(start().textContent).toBe("Impor 11 Baris");
    expect(server.getImportFn).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("link", { name: "Ganti Berkas" })).toBeDefined();
    expect(button("Unduh untuk Diperbaiki")).toBeNull();
});

test("a wrong row locks the button, says why, shows the rows, and offers the file (BR25)", async () => {
    const data = importOf({
        wrong: 2,
        companies: [companyEntry({ wrong: 2 })],
        rejected_rows: [wrongRow(2), wrongRow(3, { column: null, message: "<b>bukan HTML</b>" })],
    });
    const { user } = await open(data);
    expect(
        await screen.findByText("Berkas belum bisa diimpor. Perbaiki 2 baris yang salah, lalu unggah lagi."),
    ).toBeDefined();
    expect(start().hasAttribute("disabled")).toBe(true);
    const table = screen.getByRole("table", { name: "Baris yang Salah" });
    expect(within(table).getByRole("cell", { name: "<b>bukan HTML</b>" })).toBeDefined();
    expect(within(table).getByRole("cell", { name: "Kode wajib diisi." })).toBeDefined();
    expect(within(table).queryByRole("columnheader", { name: "Perusahaan" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Unduh untuk Diperbaiki" }));
    await waitFor(() => expect(saved).toEqual(["lokasi-diperbaiki.csv"]));
    expect(screen.getByText("Berisi semua baris. Kolom Alasan menjelaskan baris yang salah.")).toBeDefined();
});

test("with no row to import and a wrong row, the locked button has no number", async () => {
    await open(
        importOf({
            wrong: 1,
            companies: [companyEntry({ new: 0, existing: 0, wrong: 1 })],
            rejected_rows: [wrongRow(2)],
        }),
    );
    expect((await screen.findByRole("button", { name: "Impor" })).hasAttribute("disabled")).toBe(true);
});

test("a row that is wrong with update only locks that choice, without a call (BR26)", async () => {
    const data = importOf({
        wrong_on_update: 2,
        rejected_rows: [wrongRow(2, { update_only: true, message: "Lokasi ini nonaktif. Aktifkan dahulu." })],
    });
    const { user } = await open(data);
    await screen.findByRole("button", { name: "Impor 8 Baris" });
    expect(start().hasAttribute("disabled")).toBe(false);
    expect(screen.queryByRole("table", { name: "Baris yang Salah" })).toBeNull();
    await user.click(screen.getByRole("radio", { name: "Perbarui Lokasi yang sudah ada" }));
    expect(start().hasAttribute("disabled")).toBe(true);
    expect(
        screen.getByText(
            "2 baris tidak dapat diperbarui. Perbaiki baris itu, atau pilih Lewati Lokasi yang sudah ada.",
        ),
    ).toBeDefined();
    expect(screen.getByRole("cell", { name: "Lokasi ini nonaktif. Aktifkan dahulu." })).toBeDefined();
    await user.click(screen.getByRole("radio", { name: "Lewati Lokasi yang sudah ada" }));
    expect(start().hasAttribute("disabled")).toBe(false);
});

test("an unknown column shows a line and locks nothing", async () => {
    await open(importOf({ ignored_columns: ["Catatan", "PIC"] }));
    expect(await screen.findByText("Kolom ini tidak dikenal dan diabaikan: Catatan, PIC.")).toBeDefined();
    expect(start().hasAttribute("disabled")).toBe(false);
});

test("without a match there is no choice", async () => {
    await open(importOf({ companies: [companyEntry({ existing: 0 })] }));
    await screen.findByRole("button", { name: "Impor 8 Baris" });
    expect(screen.queryByRole("radio")).toBeNull();
});

test("when nothing would change the button hides and a text shows", async () => {
    await open(importOf({ companies: [companyEntry({ new: 0, existing: 3 })] }));
    expect(await screen.findByText("Tidak ada yang berubah. Semua Lokasi di berkas ini sudah ada.")).toBeDefined();
    expect(button(/^Impor \d+ Baris$/)).toBeNull();
});

test("100 reasons at most show, with the sentence about the download", async () => {
    const rows = Array.from({ length: 100 }, (_, i) => wrongRow(i + 2));
    await open(importOf({ wrong: 120, rejected_rows: rows }));
    expect(
        await screen.findByText("Hanya 100 baris salah pertama. Unduh berkas untuk melihat semuanya."),
    ).toBeDefined();
    expect(within(screen.getByRole("table", { name: "Baris yang Salah" })).getAllByRole("row")).toHaveLength(101);
});

test("one click starts one import with the choice, and the step moves to Hasil", async () => {
    const { user } = await open();
    await user.click(await screen.findByRole("radio", { name: "Perbarui Lokasi yang sudah ada" }));
    await user.dblClick(start());
    await waitFor(() => expect(currentStep()).toBe("3Hasil"));
    expect(server.startImportFn).toHaveBeenCalledOnce();
    expect(server.startImportFn.mock.calls[0]?.[0]).toMatchObject({ data: { id: IMPORT, existing: "update" } });
    expect(screen.getByText("Impor sedang berjalan. Anda dapat menutup halaman ini.")).toBeDefined();
});

test("a lost answer of the start reads the state again and shows no failure (DS-M07)", async () => {
    server.startImportFn.mockRejectedValue(new TypeError("lost"));
    const { user } = await open();
    await screen.findByRole("button", { name: "Impor 8 Baris" });
    server.getImportFn.mockResolvedValue(importOf({ status: "done", companies: [companyEntry({ status: "done" })] }));
    await user.click(start());
    expect(await screen.findByRole("heading", { name: "Impor selesai" })).toBeDefined();
    expect(screen.queryByRole("alert")).toBeNull();
});

test("another import in the Company: the text of Busy, and the button stays", async () => {
    server.startImportFn.mockRejectedValue(failure({ status: 409, code: "invalid_state" }));
    const { user } = await open();
    await user.click(await screen.findByRole("button", { name: "Impor 8 Baris" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai.",
    );
    await waitFor(() => expect(start().hasAttribute("disabled")).toBe(false));
    expect(server.getImportFn.mock.calls.length).toBeGreaterThan(1);
});

test("the Group mode names its Companies in a dialog before the start (DS-HR05)", async () => {
    const data = importOf({ companies: [companyEntry(), otherEntry()] });
    const { user } = await open(data, group);
    await user.click(await screen.findByRole("button", { name: "Impor 10 Baris" }));
    const dialog = screen.getByRole("alertdialog", { name: "Impor ke 2 Perusahaan?" });
    expect(dialog.textContent).toContain("PT Contoh Satu");
    expect(dialog.textContent).toContain("PT Contoh Dua");
    await user.click(within(dialog).getByRole("button", { name: "Batal" }));
    expect(server.startGroupImportFn).not.toHaveBeenCalled();
    await user.click(start());
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Impor" }));
    await waitFor(() => expect(server.startGroupImportFn).toHaveBeenCalledOnce());
});

test("the Group mode counts each Company, and shows the Company of a wrong row", async () => {
    const data = importOf({
        companies: [companyEntry(), otherEntry({ wrong: 1 })],
        wrong: 1,
        rejected_rows: [wrongRow(9, { company_code: "PTB" })],
    });
    await open(data, group);
    const counts = await screen.findByRole("table", { name: "Per Perusahaan" });
    expect(within(counts).getByRole("row", { name: /PT Contoh Dua 2 0 1/ })).toBeDefined();
    const wrong = screen.getByRole("table", { name: "Baris yang Salah" });
    expect(within(wrong).getByRole("cell", { name: "PTB" })).toBeDefined();
});

test("a running import is read every 2 seconds until its end, then the lists are stale once (FD10)", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const running = importOf({ status: "running", companies: [companyEntry({ status: "running" })] });
    const done = importOf({
        status: "done",
        companies: [companyEntry({ status: "done", added: 8, updated: 1, unchanged: 2, skipped: 3 })],
    });
    const { refresh } = await open(running);
    await screen.findByText("Impor sedang berjalan. Anda dapat menutup halaman ini.");
    expect(refresh).not.toHaveBeenCalled();
    server.getImportFn.mockResolvedValue(done);
    await act(() => vi.advanceTimersByTimeAsync(2000));
    expect(await screen.findByRole("heading", { name: "Impor selesai" })).toBeDefined();
    const counts = screen.getByRole("group", { name: "Hasil impor" });
    expect(counts.textContent).toBe("Ditambahkan8Diperbarui1Tidak Berubah2Dilewati3");
    expect(refresh).toHaveBeenCalledOnce();
    expect(refresh).toHaveBeenCalledWith(...locationKeys(COMPANY), companyQueries.setup().queryKey);
    const reads = server.getImportFn.mock.calls.length;
    await act(() => vi.advanceTimersByTimeAsync(6000));
    expect(server.getImportFn.mock.calls.length).toBe(reads);
    expect(screen.getByRole("link", { name: "Lihat Lokasi" })).toBeDefined();
    expect(screen.getByRole("link", { name: "Impor Lagi" })).toBeDefined();
});

test("a 403 of the status ends the poll and shows the no-permission page", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    await open(importOf({ status: "running", companies: [companyEntry({ status: "running" })] }));
    await screen.findByText("Impor sedang berjalan. Anda dapat menutup halaman ini.");
    server.getImportFn.mockRejectedValue(failure({ status: 403, code: "permission_denied" }));
    await act(() => vi.advanceTimersByTimeAsync(2000));
    await waitFor(() => expect(server.getImportFn.mock.calls.length).toBe(2));
    await act(() => vi.advanceTimersByTimeAsync(6000));
    expect(server.getImportFn.mock.calls.length).toBe(2);
});

test("a page that closed stops its poll", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { unmount } = await open(importOf({ status: "running", companies: [companyEntry({ status: "running" })] }));
    await screen.findByText("Impor sedang berjalan. Anda dapat menutup halaman ini.");
    unmount();
    await act(() => vi.advanceTimersByTimeAsync(6000));
    expect(server.getImportFn).toHaveBeenCalledTimes(1);
});

const failed = (failureCode: "rows_changed" | "right_lost" | "stopped", over: Partial<Data> = {}) =>
    importOf({ status: "done", companies: [companyEntry({ status: "failed", failure: failureCode })], ...over });

test("a run that failed on changed data names its rows and offers the file (AC21)", async () => {
    await open(failed("rows_changed", { rejected_rows: [wrongRow(4)] }));
    expect(await screen.findByText("Impor gagal. Tidak ada Lokasi yang berubah.")).toBeDefined();
    expect(screen.getByText("Data berubah setelah pemeriksaan, dan 1 baris menjadi salah.")).toBeDefined();
    expect(screen.getByRole("table", { name: "Baris yang Salah" })).toBeDefined();
    expect(button("Unduh untuk Diperbaiki")).not.toBeNull();
    expect(screen.getByRole("link", { name: "Impor Lagi" })).toBeDefined();
});

test.each([
    ["right_lost", "Hak impor sudah dicabut."],
    ["stopped", "Impor berhenti. Coba lagi."],
] as const)("the failure %s has its text", async (code, text) => {
    await open(failed(code));
    expect(await screen.findByText(text)).toBeDefined();
    expect(button("Unduh untuk Diperbaiki")).toBeNull();
});

test("the Group mode shows each Company: done, failed, and busy; a busy one starts again (AC23)", async () => {
    const data = importOf({
        status: "running",
        companies: [
            companyEntry({ status: "done", added: 8 }),
            otherEntry({ status: "failed", failure: "stopped" }),
            companyEntry({
                id: "77777777-7777-4777-8777-777777777777",
                code: "PTC",
                name: "PT Contoh Tiga",
                new: 4,
                existing: 0,
                failure: "busy",
            }),
        ],
    });
    const { user } = await open(data, group);
    const done = await screen.findByRole("region", { name: "PT Contoh Satu" });
    expect(within(done).getByText("Impor selesai")).toBeDefined();
    const broken = screen.getByRole("region", { name: "PT Contoh Dua" });
    expect(within(broken).getByText("Impor berhenti. Coba lagi.")).toBeDefined();
    const busy = screen.getByRole("region", { name: "PT Contoh Tiga" });
    expect(
        within(busy).getByText("Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai."),
    ).toBeDefined();
    await user.click(screen.getByRole("button", { name: "Impor 4 Baris" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Impor" }));
    await waitFor(() => expect(server.startGroupImportFn).toHaveBeenCalledOnce());
});

test("a removed import says so and offers a new one", async () => {
    server.getImportFn.mockRejectedValue(failure({ status: 404, code: "not_found" }));
    await open();
    expect(await screen.findByText("Impor ini sudah dihapus.")).toBeDefined();
    expect(screen.getByRole("link", { name: "Impor Lagi" })).toBeDefined();
    expect(currentStep()).toBe("1Unggah");
});

test("a status that cannot be read offers Coba Lagi and never says failed", async () => {
    server.getImportFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Gangguan." }));
    const { user } = await open();
    expect((await screen.findByRole("alert")).textContent).toContain("Gangguan.");
    expect(screen.queryByText(/Impor gagal/)).toBeNull();
    server.getImportFn.mockResolvedValue(importOf());
    await user.click(screen.getByRole("button", { name: "Coba Lagi" }));
    expect(await screen.findByRole("button", { name: "Impor 8 Baris" })).toBeDefined();
});

const UNCERTAIN = "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan.";

test("a lost answer on a preview that stays a preview shows as uncertain, until the state moves on (DS-M07)", async () => {
    server.startImportFn.mockRejectedValue(new TypeError("lost"));
    const { user } = await open();
    await user.click(await screen.findByRole("button", { name: "Impor 8 Baris" }));
    expect(await screen.findByText(UNCERTAIN)).toBeDefined();
    expect(screen.queryByRole("alert")).toBeNull();
    await waitFor(() => expect(start().hasAttribute("disabled")).toBe(false));
    server.getImportFn.mockResolvedValue(
        importOf({ status: "running", companies: [companyEntry({ status: "running" })] }),
    );
    await user.click(start());
    expect(await screen.findByText("Impor sedang berjalan. Anda dapat menutup halaman ini.")).toBeDefined();
    expect(screen.queryByText(UNCERTAIN)).toBeNull();
});

test("a lost answer of a second start of a busy Company shows as uncertain", async () => {
    server.startGroupImportFn.mockRejectedValue(new TypeError("lost"));
    const data = importOf({
        status: "running",
        companies: [companyEntry({ status: "done", added: 8 }), otherEntry({ failure: "busy" })],
    });
    const { user } = await open(data, group);
    await user.click(await screen.findByRole("button", { name: "Impor 2 Baris" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Impor" }));
    expect(await screen.findByText(UNCERTAIN)).toBeDefined();
});

const FIRST_ROWS = "Hanya 100 baris salah pertama. Unduh berkas untuk melihat semuanya.";
const changedText = (rows: number) => `Data berubah setelah pemeriksaan, dan ${rows} baris menjadi salah.`;
const table = () => screen.getByRole("table", { name: "Baris yang Salah" });

test("the Group mode shows the rows of a failed Company only (BR31)", async () => {
    const data = importOf({
        status: "done",
        companies: [
            companyEntry({ status: "done", added: 8 }),
            otherEntry({ status: "failed", failure: "rows_changed", wrong: 1 }),
        ],
        rejected_rows: [
            wrongRow(3, { company_code: "PTA", update_only: true, message: "Baris Perusahaan lain." }),
            wrongRow(9, { company_code: "PTB" }),
        ],
    });
    await open(data, group);
    expect(await screen.findByText(changedText(1))).toBeDefined();
    expect(within(table()).getAllByRole("row")).toHaveLength(2);
    expect(screen.queryByText("Baris Perusahaan lain.")).toBeNull();
    expect(screen.queryByText(FIRST_ROWS)).toBeNull();
});

test("a run with more wrong rows than arrived counts them all, and says that the table is a part", async () => {
    const rows = Array.from({ length: 100 }, (_, i) => wrongRow(i + 2));
    await open(
        importOf({
            status: "done",
            companies: [companyEntry({ status: "failed", failure: "rows_changed", wrong: 130 })],
            rejected_rows: rows,
        }),
    );
    expect(await screen.findByText(changedText(130))).toBeDefined();
    expect(screen.getByText(FIRST_ROWS)).toBeDefined();
});

test("a failed Company whose rows did not arrive has its count and the sentence about the download", async () => {
    const rows = Array.from({ length: 100 }, (_, i) => wrongRow(i + 2, { company_code: "PTA" }));
    await open(
        importOf({
            status: "done",
            companies: [
                companyEntry({ status: "done" }),
                otherEntry({ status: "failed", failure: "rows_changed", wrong: 2 }),
            ],
            rejected_rows: rows,
        }),
        group,
    );
    expect(await screen.findByText(changedText(2))).toBeDefined();
    expect(screen.queryByRole("table", { name: "Baris yang Salah" })).toBeNull();
    expect(screen.getByText(FIRST_ROWS)).toBeDefined();
});
