// The logo on the detail and on the own profile. Only the server functions and the PUT to the storage are fakes.
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY, RECORD } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../company.functions";
import type { CompanyRecord } from "../company.server";
import { CompanyPage } from "./company-page";

vi.mock("../company.functions");
const server = vi.mocked(functions);
const put = vi.fn<typeof fetch>();

const OLD = "https://files.test/bucket/old?signature=1";
const NEW = "https://files.test/bucket/new?signature=2";
const upload = (n: number) => ({
    id: `44444444-4444-4444-8444-44444444444${n}`,
    url: `https://files.test/bucket/upload-${n}?signature=secret`,
    headers: { "Content-Type": "image/png" },
});
const record: CompanyRecord = { ...RECORD, logo_url: OLD };
const own = company(COMPANY);
const png = () => new File(["png"], "Logo PT Contoh.png", { type: "image/png" });

beforeEach(() => {
    vi.resetAllMocks();
    vi.stubGlobal("fetch", put);
    put.mockResolvedValue(new Response(null, { status: 200 }));
    server.getCompanyFn.mockResolvedValue(record);
    server.getOwnCompanyFn.mockResolvedValue(record);
    server.startLogoFn.mockResolvedValueOnce(upload(1)).mockResolvedValueOnce(upload(2));
    server.completeLogoFn.mockResolvedValue({ ...record, logo_url: NEW });
});
afterEach(() => vi.unstubAllGlobals());

const WRITE = ["company_setup:read", "company_setup:write", "company:read", "company:write"];

async function open(context: ActiveContext = group, keys = WRITE) {
    const path = context.kind === "group" ? `/group/companies/${COMPANY}` : `/c/${COMPANY}/profile`;
    const view = await renderScreen(path, () => <CompanyPage context={context} id={COMPANY} />, keys);
    await screen.findByRole("heading", { level: 1 });
    // The shell of the app reads the changed keys again; here the test does it.
    view.refresh.mockImplementation((...changed) =>
        changed.forEach((queryKey) => void view.queryClient.invalidateQueries({ queryKey })),
    );
    const user = userEvent.setup({ applyAccept: false });
    const choose = async (file: File) => {
        await screen.findByRole("button", { name: "Unggah Logo" });
        await user.upload(view.container.querySelector('input[type="file"]') as HTMLInputElement, file); // reason: it is there
    };
    const shown = () => [...view.container.querySelectorAll("img")].map((image) => image.getAttribute("src"));
    return { ...view, user, choose, shown };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const alertText = async () => (await screen.findByRole("alert")).textContent;

test("AC8: the browser sends the file straight to the storage, then the new logo shows (BR8, ADR 0024)", async () => {
    const { choose, shown, refresh, queryClient } = await open();
    expect(new Set(shown())).toEqual(new Set([OLD]));
    await screen.findByText("JPEG atau PNG, paling besar 2 MB.");
    server.getCompanyFn.mockResolvedValue({ ...record, logo_url: NEW });
    const file = png();
    await choose(file);
    await screen.findByText("Logo disimpan");
    // The name of the file goes nowhere, and the file itself only to the storage.
    expect(server.startLogoFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: COMPANY, body: { content_type: "image/png", size: 3 } },
    });
    expect(put).toHaveBeenCalledExactlyOnceWith(
        upload(1).url,
        expect.objectContaining({
            method: "PUT",
            body: file,
            headers: { "Content-Type": "image/png" },
            credentials: "omit",
            referrerPolicy: "no-referrer",
        }),
    );
    expect(server.completeLogoFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: COMPANY, upload_id: upload(1).id },
    });
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
    await waitFor(() => expect(new Set(shown())).toEqual(new Set([NEW])));
    // The signed address of the transfer stays in no cache.
    const kept = [
        ...queryClient
            .getQueryCache()
            .getAll()
            .map(({ state }) => state),
        ...queryClient
            .getMutationCache()
            .getAll()
            .map(({ state }) => state),
    ];
    expect(JSON.stringify(kept)).not.toContain("signature=secret");
});

test("the button waits while the file is on its way, and a second file cannot start", async () => {
    let arrive = () => {};
    put.mockImplementation(() => new Promise((resolve) => (arrive = () => resolve(new Response()))));
    const { choose } = await open();
    await choose(png());
    expect((await button("Mengunggah...")).disabled).toBe(true);
    expect((await button("Hapus Logo")).disabled).toBe(true);
    await waitFor(() => expect(put).toHaveBeenCalledOnce());
    arrive();
    await button("Unggah Logo");
});

test.each<[string, () => void]>([
    ["the storage refuses it", () => put.mockResolvedValueOnce(new Response("<Error>", { status: 403 }))],
    ["the network or the policy stops it", () => put.mockRejectedValueOnce(new TypeError("Failed to fetch"))],
    [
        "the API has no storage",
        () =>
            server.startLogoFn
                .mockReset()
                .mockRejectedValueOnce(failure({ status: 503, code: "unavailable" }))
                .mockResolvedValueOnce(upload(2)),
    ],
    [
        "the upload ended before its completion",
        () => server.completeLogoFn.mockRejectedValueOnce(failure({ status: 404, code: "not_found" })),
    ],
])("AC9: when %s, the old logo stays, and Coba Lagi starts a new transfer (BR9)", async (_name, fail) => {
    fail();
    const { choose, shown, user } = await open();
    await choose(png());
    expect(await alertText()).toContain("Logo belum tersimpan. Data Perusahaan tidak berubah.");
    expect(new Set(shown())).toEqual(new Set([OLD]));
    expect(screen.queryByText("Logo disimpan")).toBeNull();
    await user.click(await button("Coba Lagi"));
    await screen.findByText("Logo disimpan");
    expect(server.startLogoFn).toHaveBeenCalledTimes(2);
    expect(put.mock.lastCall?.[0]).toBe(upload(2).url);
    expect(screen.queryByRole("alert")).toBeNull();
});

test("a lost answer of the completion is uncertain, and the page reads the logo again (DS-M07)", async () => {
    server.completeLogoFn.mockRejectedValueOnce(new TypeError("lost"));
    const { choose, refresh } = await open();
    await choose(png());
    expect(await alertText()).toContain("Status logo belum pasti. Periksa logo di halaman ini, atau coba lagi.");
    await button("Coba Lagi");
    expect(refresh).toHaveBeenCalled();
});

const TOO_LARGE = "File ini lebih besar dari 2 MB. Pilih gambar yang lebih kecil.";
const REFUSED = "File ini bukan gambar JPEG atau PNG yang dapat dibaca.";

test.each([
    ["too large", new File([new Uint8Array(2 * 1024 * 1024 + 1)], "a.png", { type: "image/png" }), TOO_LARGE],
    ["of another kind", new File(["<svg/>"], "a.svg", { type: "image/svg+xml" }), REFUSED],
    ["empty", new File([], "a.png", { type: "image/png" }), REFUSED],
])("a file that is %s says so at once, without a request", async (_name, file, text) => {
    const { choose } = await open();
    await choose(file);
    expect(await alertText()).toBe(text);
    missing("Coba Lagi");
    expect(server.startLogoFn).not.toHaveBeenCalled();
    expect(put).not.toHaveBeenCalled();
});

test("a file of exactly 2 MB is sent", async () => {
    const { choose } = await open();
    await choose(new File([new Uint8Array(2 * 1024 * 1024)], "a.jpg", { type: "image/jpeg" }));
    await screen.findByText("Logo disimpan");
});

test.each([
    ["a file that only says it is an image", { status: 422, code: "validation_failed" }, REFUSED],
    ["more bytes than announced", { status: 413, code: "payload_too_large" }, TOO_LARGE],
])("AC8: the server refuses %s, and the old logo stays (BR8)", async (_name, shape, text) => {
    server.completeLogoFn.mockRejectedValue(failure(shape));
    const { choose, shown } = await open();
    await choose(png());
    expect(await alertText()).toBe(text);
    missing("Coba Lagi");
    expect(new Set(shown())).toEqual(new Set([OLD]));
});

test("a refused start shows its own text, without a button that would fail again", async () => {
    server.startLogoFn
        .mockReset()
        .mockRejectedValue(failure({ status: 429, code: "rate_limited", message: "Tunggu." }));
    const { choose } = await open();
    await choose(png());
    expect(await alertText()).toBe("Tunggu.");
    missing("Coba Lagi");
    expect(put).not.toHaveBeenCalled();
});

test("an address that is no storage gets no file (FS03)", async () => {
    server.startLogoFn.mockReset().mockResolvedValue({ ...upload(1), url: "http://files.test/upload" });
    const { choose } = await open();
    await choose(png());
    expect(await alertText()).toContain("Logo belum tersimpan.");
    expect(put).not.toHaveBeenCalled();
});

test("a draft of the form beside the logo stays", async () => {
    const { choose, user } = await open();
    const name = await screen.findByRole<HTMLInputElement>("textbox", { name: "Nama" });
    await user.type(name, " A");
    await choose(png());
    await screen.findByText("Logo disimpan");
    expect(name.value).toBe("PT Contoh Satu A");
    expect(screen.queryByText(/^Data ini sudah berubah/)).toBeNull();
});

test("AC4: the own profile uses the operations of the Company mode (BR4)", async () => {
    server.startOwnLogoFn.mockResolvedValue(upload(1));
    server.completeOwnLogoFn.mockResolvedValue({ ...record, logo_url: NEW });
    server.removeOwnLogoFn.mockResolvedValue(undefined);
    const { choose, user } = await open(own);
    await choose(png());
    await screen.findByText("Logo disimpan");
    expect(server.startOwnLogoFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { content_type: "image/png", size: 3 } },
    });
    expect(server.completeOwnLogoFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, upload_id: upload(1).id },
    });
    await user.click(await button("Hapus Logo"));
    await user.click(await button("Hapus"));
    await screen.findByText("Logo dihapus");
    expect(server.removeOwnLogoFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own } });
    expect(server.startLogoFn).not.toHaveBeenCalled();
    expect(server.removeLogoFn).not.toHaveBeenCalled();
});

test("Hapus Logo asks first and names the Company, then the initials show (DS-O06, FF08)", async () => {
    server.removeLogoFn.mockResolvedValue(undefined);
    const { user, shown } = await open();
    await user.click(await button("Hapus Logo"));
    await screen.findByRole("alertdialog", { name: "Hapus logo PT Contoh Satu?" });
    screen.getByText("Inisial Perusahaan tampil sebagai gantinya. Tindakan ini tidak dapat dibatalkan.");
    await user.click(await button("Batal"));
    expect(server.removeLogoFn).not.toHaveBeenCalled();
    await user.click(await button("Hapus Logo"));
    server.getCompanyFn.mockResolvedValue({ ...record, logo_url: null });
    await user.click(await button("Hapus"));
    await screen.findByText("Logo dihapus");
    expect(server.removeLogoFn).toHaveBeenCalledExactlyOnceWith({ data: { context: group, id: COMPANY } });
    await waitFor(() => expect(shown()).toEqual([]));
    screen.getAllByText("PC");
    missing("Hapus Logo");
    // The button that opened the dialog is gone, so the focus has another place (DS-A07).
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("region", { name: "Logo" })));
});

test("a failed removal says so in the dialog, and the logo stays", async () => {
    server.removeLogoFn.mockRejectedValue(failure({ code: "invalid_state", message: "Status sudah berubah." }));
    const { user, shown } = await open();
    await user.click(await button("Hapus Logo"));
    await user.click(await button("Hapus"));
    expect(await alertText()).toBe("Status sudah berubah.");
    await user.click(await button("Batal"));
    expect(new Set(shown())).toEqual(new Set([OLD]));
});

test.each<[string, CompanyRecord, string[]]>([
    ["a reader", record, ["company_setup:read"]],
    ["an inactive Company", { ...record, status: "inactive" }, WRITE],
])("%s shows the logo without an action (BR5, FS12)", async (_name, read, keys) => {
    server.getCompanyFn.mockResolvedValue(read);
    const { shown } = await open(group, keys);
    expect(shown()).toEqual([OLD]);
    missing("Unggah Logo");
    missing("Hapus Logo");
});

test.each([
    ["does not load", OLD, true],
    ["is no https address", "javascript:alert(1)", false],
    ["comes without encryption from another machine", "http://files.test/logo", false],
])("a logo whose address %s shows the initials (FS03, BR8)", async (_name, logo_url, broken) => {
    server.getCompanyFn.mockResolvedValue({ ...record, logo_url });
    const { container, shown } = await open(group, ["company_setup:read"]);
    if (broken) fireEvent.error(container.querySelector("img") as HTMLImageElement); // reason: it is there
    expect(shown()).toEqual([]);
    screen.getByText("PC");
});
