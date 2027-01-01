import { group } from "@hris/web-core/active-context";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as copy from "../copy.functions";
import type { CopyPreview } from "../copy.server";
import * as functions from "../organization.functions";
import { CopyWizard } from "./copy-wizard";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
vi.mock("../group-roles.functions");
vi.mock("../copy.functions");
const server = vi.mocked(copy);

const WRITE = ["organization_setup:read", "organization_setup:write"];
const ALL = [...WRITE, "organization_setup:grant"];
const FIRST = "a".repeat(64);
const SECOND = "b".repeat(64);
const preview: CopyPreview = {
    new_divisions: [
        { id: "d0", name: "Direksi", parent_name: null },
        { id: "d1", name: "HR", parent_name: "Direksi" },
    ],
    new_roles: [
        {
            id: "r0",
            division_name: "HR",
            position_name: "Manager",
            rights: [{ module: "Struktur Organisasi", labels: ["Lihat", "Kelola"] }],
        },
    ],
    skipped: { divisions: [{ id: "d0", name: "Gudang", parent_name: null }], roles: [] },
    fingerprint: FIRST,
};
const result = { divisions_added: 2, roles_added: 1, divisions_skipped: 1, roles_skipped: 0 };

beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(functions.companyOptionsFn).mockImplementation(async ({ data: { ids } }) =>
        [
            { id: COMPANY, label: "PT A", hint: "PTA" },
            { id: OTHER_COMPANY, label: "PT B", hint: "PTB" },
        ].filter(({ id }) => !ids || ids.includes(id)),
    );
    server.previewCopyFn.mockResolvedValue(preview);
    server.copyStructureFn.mockResolvedValue(result);
});

async function open(keys = ALL) {
    const view = await renderScreen(
        "/group/organization/copy",
        () => <CopyWizard search={{ company: OTHER_COMPANY }} />,
        keys,
    );
    await screen.findByRole("combobox", { name: "Ke: PT B" });
    return { ...view, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const step = () => screen.getByRole("list", { name: "Salin Struktur" }).querySelector("[aria-current]")?.textContent;
const box = () => screen.queryByRole("checkbox", { name: "Salin juga hak aksesnya" });
async function pick(user: User, field: RegExp, option: RegExp) {
    await user.click(screen.getByRole("combobox", { name: field }));
    await user.click(await screen.findByRole("option", { name: option }));
}
async function toCheck(keys = ALL) {
    const view = await open(keys);
    await pick(view.user, /^Dari/, /PT A/);
    await view.user.click(await button("Lanjut"));
    await screen.findByText("Divisi dan Jabatan baru");
    return view;
}

test("the first step needs two different Companies (DS-O04, DS-F05)", async () => {
    const { user } = await open();
    expect(step()).toContain("Pilih Perusahaan");
    screen.getByText("Lengkapi: Dari.");
    expect((await button("Lanjut")).disabled).toBe(true);
    await pick(user, /^Dari/, /PT B/);
    await user.tab();
    await screen.findByText("Pilih Perusahaan yang berbeda.");
    screen.getByText("Perbaiki: Dari.");
    expect((await button("Lanjut")).disabled).toBe(true);
    await pick(user, /^Dari/, /PT A/);
    expect((await button("Lanjut")).disabled).toBe(false);
    expect(server.previewCopyFn).not.toHaveBeenCalled();
});

test("AC14: the check shows what is new with its rights, and what is skipped (BR14)", async () => {
    await toCheck();
    expect(step()).toContain("Periksa");
    expect(server.previewCopyFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, body: { source_company_id: COMPANY, target_company_id: OTHER_COMPANY } },
    });
    screen.getByText("Struktur Organisasi: Lihat, Kelola");
    screen.getByText("Dilewati karena sudah ada");
    screen.getByText("Gudang");
    expect(server.copyStructureFn).not.toHaveBeenCalled();
});

test("the box of the rights shows only with the right to give them (FS12, BR18)", async () => {
    await toCheck(WRITE);
    expect(box()).toBeNull();
});

test("a copy without the rights ends with a summary, and only there it runs (DS-F05, DS-HR05)", async () => {
    const { user, router, refresh } = await toCheck();
    await user.click(await button("Lanjut"));
    expect(step()).toContain("Salin");
    screen.getByText("Berlaku untuk 1 Perusahaan: PT B.");
    screen.getByText("Tidak disalin");
    expect(server.copyStructureFn).not.toHaveBeenCalled();
    await user.click(await button("Salin"));
    await screen.findByText("Struktur disalin");
    expect(server.copyStructureFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: group,
            body: {
                source_company_id: COMPANY,
                target_company_id: OTHER_COMPANY,
                fingerprint: FIRST,
                include_keys: false,
            },
        },
    });
    expect(refresh).toHaveBeenCalledWith(
        ["organization", group, "structure", OTHER_COMPANY],
        ["organization", { kind: "company", companyId: OTHER_COMPANY }, "structure", OTHER_COMPANY],
    );
    await waitFor(() => expect(router.state.location.href).toBe(`/group/organization?company=${OTHER_COMPANY}`));
});

test("the rights go along only with a reason (BR14, BR18)", async () => {
    const { user } = await toCheck();
    expect(screen.queryByRole("combobox", { name: /^Alasan/ })).toBeNull();
    await user.click(box() as HTMLElement);
    screen.getByText("Lengkapi: Alasan.");
    expect((await button("Lanjut")).disabled).toBe(true);
    await pick(user, /^Alasan/, /Penyiapan awal/);
    await user.click(await button("Lanjut"));
    screen.getByText("Ikut disalin");
    await user.click(await button("Salin"));
    await screen.findByText("Struktur disalin");
    expect(server.copyStructureFn.mock.calls[0]?.[0].data.body).toMatchObject({
        include_keys: true,
        reason: "first_setup",
    });
});

test("a changed source asks for a new check, and the rights must be confirmed again (FF06, AB3)", async () => {
    server.copyStructureFn.mockRejectedValueOnce(failure({ code: "stale_version", message: "umum" }));
    const { user } = await toCheck();
    await user.click(box() as HTMLElement);
    await pick(user, /^Alasan/, /Lainnya/);
    await user.click(await button("Lanjut"));
    await user.click(await button("Salin"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Struktur asal sudah berubah. Periksa kembali sebelum menyalin.",
    );
    expect(screen.queryByRole("button", { name: "Salin" })).toBeNull();
    server.previewCopyFn.mockResolvedValue({ ...preview, fingerprint: SECOND });
    await user.click(await button("Periksa Kembali"));
    await screen.findByText("Divisi dan Jabatan baru");
    expect(box()?.getAttribute("aria-checked")).toBe("false");
    await user.click(await button("Lanjut"));
    await user.click(await button("Salin"));
    await screen.findByText("Struktur disalin");
    expect(server.copyStructureFn.mock.calls[1]?.[0].data.body.fingerprint).toBe(SECOND);
});

test("a refused copy says why and stays; a lost answer is uncertain (AB3, DS-M07)", async () => {
    server.copyStructureFn.mockRejectedValueOnce(
        failure({ status: 403, code: "permission_denied", message: "Anda tidak memiliki akses." }),
    );
    server.copyStructureFn.mockRejectedValueOnce(failure({ status: 0, code: "no_connection", message: "Putus." }));
    const { user } = await toCheck();
    await user.click(await button("Lanjut"));
    await user.click(await button("Salin"));
    expect((await screen.findByRole("alert")).textContent).toBe("Anda tidak memiliki akses.");
    await user.click(await button("Salin"));
    await screen.findByText("Status penyimpanan belum pasti. Periksa struktur organisasi dahulu.");
});

test("Lanjut has its arrow after the text in both steps (DS-N06)", async () => {
    const { user } = await open();
    expect((await button("Lanjut")).firstChild?.textContent).toBe("Lanjut");
    await pick(user, /^Dari/, /PT A/);
    await user.click(await button("Lanjut"));
    await screen.findByText("Divisi dan Jabatan baru");
    expect((await button("Lanjut")).firstChild?.textContent).toBe("Lanjut");
});

test("with nothing new there is no way on", async () => {
    server.previewCopyFn.mockResolvedValue({ ...preview, new_divisions: [], new_roles: [] });
    const { user } = await open();
    await pick(user, /^Dari/, /PT A/);
    await user.click(await button("Lanjut"));
    await screen.findByText("Tidak ada Divisi atau Jabatan baru untuk disalin.");
    expect(screen.queryByRole("button", { name: "Lanjut" })).toBeNull();
    await button("Kembali");
});

test("Kembali keeps the choices and allows the next check", async () => {
    const { user } = await toCheck();
    await user.click(await button("Kembali"));
    screen.getByRole("combobox", { name: "Dari: PT A" });
    await user.click(await button("Lanjut"));
    await screen.findByText("Divisi dan Jabatan baru");
    expect(server.previewCopyFn).toHaveBeenCalledTimes(2);
});

test("a refused check stays in the first step (FF06)", async () => {
    server.previewCopyFn.mockRejectedValue(failure({ status: 404, code: "not_found", message: "Tidak ditemukan." }));
    const { user } = await open();
    await pick(user, /^Dari/, /PT A/);
    await user.click(await button("Lanjut"));
    expect((await screen.findByRole("alert")).textContent).toBe("Tidak ditemukan.");
    expect(step()).toContain("Pilih Perusahaan");
});

test("a check changes nothing, so its lost answer is a plain failure in both steps (DS-M07)", async () => {
    const lost = failure({ status: 0, code: "no_connection", message: "Koneksi terputus." });
    server.previewCopyFn.mockRejectedValueOnce(lost);
    server.copyStructureFn.mockRejectedValueOnce(failure({ code: "stale_version", message: "umum" }));
    const { user } = await open();
    await pick(user, /^Dari/, /PT A/);
    await user.click(await button("Lanjut"));
    expect((await screen.findByRole("alert")).textContent).toBe("Koneksi terputus.");
    await user.click(await button("Lanjut"));
    await screen.findByText("Divisi dan Jabatan baru");
    await user.click(await button("Lanjut"));
    await user.click(await button("Salin"));
    server.previewCopyFn.mockRejectedValueOnce(lost);
    await user.click(await button("Periksa Kembali"));
    await screen.findByText("Koneksi terputus.");
    // The old check stays refused, so the only way on is another check.
    await button("Periksa Kembali");
});

test("a new step takes the focus, and a navigation asks first (DS-A07, DS-O05)", async () => {
    const { user, router } = await toCheck();
    expect(document.activeElement?.textContent).toBe("Periksa");
    await act(async () => void router.navigate({ to: "/group" }));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Batal"));
    expect(router.state.location.pathname).toBe("/group/organization/copy");
});
