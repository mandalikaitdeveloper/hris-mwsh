import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, RECORD } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../company.functions";
import type { CompanyRecord } from "../company.server";
import { CompanyPage } from "./company-page";

vi.mock("../company.functions");
const server = vi.mocked(functions);

const record: CompanyRecord = RECORD;
const own = company(COMPANY);
const GROUP_ALL = ["company_setup:read", "company_setup:write", "company_setup:change_status"];
const COMPANY_ALL = ["company:read", "company:write"];

beforeEach(() => {
    vi.resetAllMocks();
    server.getCompanyFn.mockResolvedValue(record);
    server.getOwnCompanyFn.mockResolvedValue(record);
});

async function open(context: ActiveContext = group, keys = context.kind === "group" ? GROUP_ALL : COMPANY_ALL) {
    const path = context.kind === "group" ? `/group/companies/${COMPANY}` : `/c/${COMPANY}/profile`;
    const view = await renderScreen(path, () => <CompanyPage context={context} id={COMPANY} />, keys);
    await screen.findByRole("heading", { level: 1 });
    return { ...view, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const field = (name: string) => screen.findByRole<HTMLInputElement>("textbox", { name });

test("the detail shows the name, the status, the way back, and the form (DS-F03)", async () => {
    await open();
    screen.getByRole("heading", { level: 1, name: "PT Contoh Satu" });
    screen.getByText("Aktif");
    screen.getByText("Grup"); // DS-HR05
    expect(screen.getByRole("link", { name: "Kembali" }).getAttribute("href")).toBe("/group/companies");
    expect((await field("Kode")).value).toBe("PTA");
    expect((await field("Alamat")).value).toBe("Jalan Contoh 1");
    expect((await field("Telepon")).value).toBe("");
    expect((await button("Simpan")).disabled).toBe(true);
    expect(screen.queryByText(/^Lengkapi/)).toBeNull();
    expect(server.getCompanyFn).toHaveBeenCalledOnce();
});

test("a save stays on the page, and the next one sends the new version (FD11, DS-O04)", async () => {
    server.changeCompanyFn.mockImplementation(async ({ data }) => ({
        ...record,
        ...data.body,
        version: data.body.version + 1,
    }));
    const { user, refresh } = await open();
    await user.type(await field("Nama"), " Baru");
    await user.click(await button("Simpan"));
    await screen.findByText("Perusahaan disimpan");
    screen.getByRole("heading", { level: 1, name: "PT Contoh Satu Baru" });
    await waitFor(async () => expect((await button("Simpan")).disabled).toBe(true));
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
    await user.type(await field("Telepon"), "021");
    await user.click(await button("Simpan"));
    const versions = () => server.changeCompanyFn.mock.calls.map(([options]) => options.data.body.version);
    await waitFor(() => expect(versions()).toEqual([3, 4]));
});

test("AC2: a taken code shows at its field on the detail too (FF06)", async () => {
    const details = [{ path: "code", code: "taken", message: "x" }];
    server.changeCompanyFn.mockRejectedValue(failure({ code: "code_taken", details }));
    const { user } = await open();
    await user.type(await field("Kode"), "B");
    await user.click(await button("Simpan"));
    await screen.findByText("Kode ini sudah dipakai.");
    expect((await field("Kode")).value).toBe("PTAB");
});

test("AB4: an old version shows the banner, keeps the draft, and Muat Ulang asks first (FD11, DS-M09)", async () => {
    server.changeCompanyFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user, queryClient, refresh } = await open();
    refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    await user.type(await field("Nama"), " A");
    server.getCompanyFn.mockResolvedValue({ ...record, name: "PT Diubah", version: 9 });
    await user.click(await button("Simpan"));
    expect((await screen.findByRole("status")).textContent).toContain("Data ini sudah berubah.");
    expect((await field("Nama")).value).toBe("PT Contoh Satu A");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Batal"));
    expect((await field("Nama")).value).toBe("PT Contoh Satu A");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect((await field("Nama")).value).toBe("PT Diubah");
    expect(screen.queryByRole("status")).toBeNull();
});

test("a reader sees text and no action; an empty value says so (DS-O03)", async () => {
    await open(group, ["company_setup:read"]);
    screen.getByText("Jalan Contoh 1");
    screen.getByText("Belum diisi");
    expect(screen.queryByRole("textbox")).toBeNull();
    missing("Simpan");
    missing("Nonaktifkan");
});

test("an inactive Company is text, with Aktifkan as the only action (BR5)", async () => {
    server.getCompanyFn.mockResolvedValue({ ...record, status: "inactive" });
    await open();
    screen.getByText("Nonaktif");
    expect(screen.queryByRole("textbox")).toBeNull();
    missing("Simpan");
    missing("Nonaktifkan");
    await button("Aktifkan");
});

test("AC3, AC4: the own profile shows the code as text and has no status action (BR3, BR4)", async () => {
    server.changeOwnCompanyFn.mockResolvedValue({ ...record, version: 4 });
    const { user } = await open(own);
    screen.getByText("PTA");
    expect(screen.queryByRole("textbox", { name: "Kode" })).toBeNull();
    missing("Nonaktifkan");
    expect(screen.queryByRole("link", { name: "Kembali" })).toBeNull();
    await user.type(await field("Alamat"), " B");
    await user.click(await button("Simpan"));
    await screen.findByText("Perusahaan disimpan");
    expect(server.changeOwnCompanyFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: own,
            body: {
                name: "PT Contoh Satu",
                address: "Jalan Contoh 1 B",
                phone: "",
                email: "halo@contoh.test",
                version: 3,
            },
        },
    });
    expect(server.getCompanyFn).not.toHaveBeenCalled();
});

async function openStatus(name: "Nonaktifkan" | "Aktifkan") {
    const view = await open();
    await view.user.click(await button(name));
    await screen.findByRole("alertdialog", { name: `${name} PT Contoh Satu?` });
    return view;
}
async function pick(user: ReturnType<typeof userEvent.setup>, reason: string) {
    await user.click(screen.getByRole("combobox", { name: /Alasan/ }));
    await user.click(await screen.findByRole("option", { name: reason }));
}

test("AC5: a deactivation needs a reason, then the page turns to text (BR5, FF08)", async () => {
    server.deactivateCompanyFn.mockResolvedValue({ ...record, status: "inactive", version: 4 });
    const { user, refresh } = await openStatus("Nonaktifkan");
    screen.getByText("Semua orang di Perusahaan ini langsung tidak dapat memakai aplikasi. Datanya tetap tersimpan.");
    screen.getByText("Lengkapi: Alasan.");
    expect((await button("Nonaktifkan")).disabled).toBe(true);
    await user.click(screen.getByRole("combobox", { name: /Alasan/ }));
    expect(screen.getAllByRole("option").map((option) => option.textContent)).toEqual([
        "Kegiatan berhenti",
        "Berhenti sementara",
        "Salah data",
        "Lainnya",
    ]);
    await user.click(screen.getByRole("option", { name: "Berhenti sementara" }));
    await user.click(await button("Nonaktifkan"));
    await screen.findByText("Perusahaan dinonaktifkan");
    expect(server.deactivateCompanyFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: COMPANY, body: { reason: "operations_paused", version: 3 } },
    });
    await button("Aktifkan");
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
});

test("AC5: an activation has its own reasons and opens the form again (BR5)", async () => {
    server.getCompanyFn.mockResolvedValue({ ...record, status: "inactive" });
    server.activateCompanyFn.mockResolvedValue({ ...record, version: 4 });
    const { user } = await openStatus("Aktifkan");
    screen.getByText("Orang dengan akses dapat memakai aplikasi lagi.");
    await pick(user, "Kegiatan dimulai lagi");
    await user.click(await button("Aktifkan"));
    await screen.findByText("Perusahaan diaktifkan");
    expect(server.activateCompanyFn.mock.calls[0]?.[0].data.body).toEqual({ reason: "operations_resumed", version: 3 });
    await field("Nama");
});

test("a status that changed elsewhere shows its text in the dialog, and the page reads again (FF06)", async () => {
    server.deactivateCompanyFn.mockRejectedValue(failure({ code: "invalid_state", message: "Status sudah berubah." }));
    const { user, refresh } = await openStatus("Nonaktifkan");
    await pick(user, "Lainnya");
    await user.click(await button("Nonaktifkan"));
    expect((await screen.findByRole("alert")).textContent).toBe("Status sudah berubah.");
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
});

test("a deactivation with a draft asks for the draft first (DS-O05)", async () => {
    const { user } = await open();
    await user.type(await field("Nama"), " A");
    await user.click(await button("Nonaktifkan"));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Buang"));
    await screen.findByRole("alertdialog", { name: "Nonaktifkan PT Contoh Satu?" });
});

test("a navigation with a draft asks first, and Batal stays (DS-O05, DS-HR04)", async () => {
    const { user, router } = await open();
    await user.type(await field("Nama"), " A");
    const leave = () => act(async () => void router.navigate({ to: "/group" }));
    await leave();
    await user.click(await button("Batal"));
    expect(router.state.location.pathname).toBe(`/group/companies/${COMPANY}`);
    expect((await field("Nama")).value).toBe("PT Contoh Satu A");
    await leave();
    await user.click(await button("Buang"));
    await waitFor(() => expect(router.state.location.pathname).toBe("/group"));
});

test("a change elsewhere without a draft reaches the text of a reader by itself (FD11)", async () => {
    const { queryClient } = await open(group, ["company_setup:read"]);
    server.getCompanyFn.mockResolvedValue({ ...record, name: "PT Diubah", version: 9 });
    await act(() => queryClient.invalidateQueries({ queryKey: ["company"] }));
    await screen.findByRole("heading", { level: 1, name: "PT Diubah" });
});
