// The rights dialog of a Jabatan (both modes) and of a Group role (L10, L11).
import { group } from "@hris/web-core/active-context";
import { onlineManager } from "@tanstack/react-query";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ReactNode, useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { GROUP_ROLE, GROUP_ROLE_RIGHTS, GROUP_ROLES, JABATAN, ROLE_RIGHTS } from "../fake-api";
import * as groupRoles from "../group-roles.functions";
import * as functions from "../organization.functions";
import type { RoleRights } from "../organization.server";
import { GroupRoleRightsDialog, type RightsSource, RoleRightsDialog } from "./rights-dialog";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
vi.mock("../group-roles.functions");
const server = vi.mocked(functions);
const groupServer = vi.mocked(groupRoles);

const own = { kind: "company", companyId: COMPANY } as const;
const COMPANY_ALL = ["organization:read", "organization:write", "organization:delete", "organization:grant"];
const GROUP_ALL = ["organization_setup:read", "organization_setup:delete", "organization_setup:grant"];
const GROUP_ROLE_ALL = ["group_role:read", "group_role:delete", "group_role:grant"];
const { modules, keys, holders } = ROLE_RIGHTS;
const record: RoleRights = {
    id: JABATAN,
    name: "HR · Manager",
    is_system: false,
    is_own: false,
    modules,
    keys,
    people_count: 3,
    holders,
    version: 5,
};

beforeEach(() => {
    vi.resetAllMocks();
    server.getRoleFn.mockResolvedValue(record);
    server.getGroupCompanyRoleFn.mockResolvedValue(record);
    groupServer.getGroupRoleFn.mockResolvedValue(GROUP_ROLE_RIGHTS);
});

afterEach(() => onlineManager.setOnline(true));

const SOURCE = "cccccccc-cccc-4ccc-8ccc-ccccccccccc1";
const SOURCES: RightsSource[] = [{ id: SOURCE, name: "Direksi · Direktur" }];

/** The dialog opens from a button, so it has a place to give the focus back to. */
function Opener({ children }: { children: (close: () => void) => ReactNode }) {
    const [open, setOpen] = useState(false);
    return (
        <>
            <button type="button" onClick={() => setOpen(true)}>
                Buka dialog
            </button>
            {open && children(() => setOpen(false))}
        </>
    );
}
async function show(path: string, ui: (close: () => void) => ReactNode, held: string[]) {
    const view = await renderScreen(path, () => <Opener>{ui}</Opener>, held);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Buka dialog" }));
    await screen.findByRole("dialog", { name: /^Hak Akses · / });
    await screen.findByRole("region", { name: "Pengguna" });
    return { ...view, user };
}
const jabatan =
    (over: Partial<Parameters<typeof RoleRightsDialog>[0]> = {}) =>
    (close: () => void) => (
        <RoleRightsDialog
            place={{ mode: "company", companyId: COMPANY }}
            roleId={JABATAN}
            sources={SOURCES}
            onClose={close}
            {...over}
        />
    );
const open = (held = COMPANY_ALL, over: Parameters<typeof jabatan>[0] = {}) =>
    show(`/c/${COMPANY}/organization`, jabatan(over), held);
const openPrepared = (held = GROUP_ALL) =>
    show(
        `/group/organization?company=${COMPANY}`,
        jabatan({ place: { mode: "group", companyId: COMPANY }, companyName: "PT A" }),
        held,
    );
const openGroupRole = (held = GROUP_ROLE_ALL) =>
    show("/group/organization", (close) => <GroupRoleRightsDialog roleId={GROUP_ROLE} onClose={close} />, held);

type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const part = (module: string) => within(screen.getByRole("region", { name: module }));
const level = (module: string, name: string) => part(module).getByRole<HTMLButtonElement>("radio", { name });
const tick = (name: string) => part("Struktur Organisasi").getByRole<HTMLButtonElement>("checkbox", { name });
const chosen = (module: string) =>
    part(module)
        .getAllByRole("radio")
        .find((radio) => radio.getAttribute("aria-checked") === "true")?.textContent;
const nav = (name: RegExp) =>
    within(screen.getByRole("navigation", { name: "Modul" })).getByRole<HTMLButtonElement>("button", { name });
const closed = () => waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
async function closedToOpener() {
    await closed();
    await waitFor(() => expect(document.activeElement?.textContent).toBe("Buka dialog"));
}
async function reason(user: User, name: string) {
    await user.click(screen.getByRole("combobox", { name: /^Alasan/ }));
    await user.click(await screen.findByRole("option", { name }));
}
const question = (people: number) =>
    screen.findByRole("alertdialog", { name: `Cabut hak akses dari ${people} orang?` });
const noQuestion = () => expect(screen.queryByRole("alertdialog")).toBeNull();

test("the dialog shows the name, the reach, and the level of each module (AC5, DS-F09)", async () => {
    await open();
    screen.getByRole("dialog", { name: "Hak Akses · HR · Manager" });
    screen.getByText("Perubahan berlaku untuk 3 orang setelah disimpan.");
    expect(screen.queryByText(/^Berlaku untuk/)).toBeNull();
    expect(chosen("Struktur Organisasi")).toBe("Lihat");
    expect(chosen("Pengguna")).toBe("Tidak Ada");
    screen.getByText("Belum ada perubahan");
    expect((await button("Simpan Hak Akses")).disabled).toBe(true);
    expect(screen.queryByText(/^Lengkapi/)).toBeNull(); // nothing to save yet
    expect(server.getRoleFn).toHaveBeenCalledOnce();
});

test("the navigation counts each module, and shows one of them or all", async () => {
    const { user } = await open();
    nav(/^Semua Modul$/);
    expect(nav(/^Struktur Organisasi\s*1\/3$/).getAttribute("aria-pressed")).toBe("false");
    await user.click(nav(/^Pengguna\s*0\/1$/));
    expect(screen.queryByRole("region", { name: "Struktur Organisasi" })).toBeNull();
    await user.click(level("Pengguna", "Lihat"));
    nav(/^Pengguna\s*1\/1$/);
    await user.click(nav(/^Semua Modul$/));
    screen.getByRole("region", { name: "Struktur Organisasi" });
});

test("the search finds modules and rights, and says when nothing matches", async () => {
    const { user } = await open();
    const search = screen.getByRole("textbox", { name: "Cari modul atau hak akses" });
    await user.type(search, "permanen{Enter}");
    tick("Hapus permanen");
    expect(screen.queryByRole("checkbox", { name: "Atur hak akses" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Pengguna" })).toBeNull();
    await user.clear(search);
    await user.type(search, "zzz");
    screen.getByText("Tidak ada hak akses yang cocok");
    screen.getByText("Ubah pencarian, atau pilih Semua Modul.");
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("the footer counts what the draft adds and takes", async () => {
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    screen.getByText("Perubahan belum disimpan");
    screen.getByText("+1 ditambahkan");
    expect(screen.queryByText(/dicabut$/)).toBeNull();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    screen.getByText("−1 dicabut");
    expect(screen.queryByText(/ditambahkan$/)).toBeNull();
});

test("a change needs a reason, names its reach, and sends the complete set with its version (BR5, BR13, FD11)", async () => {
    server.replaceRoleKeysFn.mockResolvedValue({ ...record, keys: ["tree:see", "tree:edit"], version: 6 });
    const { user, refresh } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    screen.getByText("Lengkapi: Alasan.");
    screen.getByText("Perubahan berlaku untuk 3 orang setelah disimpan.");
    expect((await button("Simpan Hak Akses")).disabled).toBe(true);
    await reason(user, "Tugas bertambah");
    await user.click(await button("Simpan Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(server.replaceRoleKeysFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: own,
            id: JABATAN,
            body: { keys: ["tree:see", "tree:edit"], reason: "duty_added", version: 5 },
        },
    });
    expect(refresh).toHaveBeenCalledWith(
        ["organization", group, "structure", COMPANY],
        ["organization", own, "structure", COMPANY],
    );
    // The next opening starts with the saved record, so its save sends the new version.
    await closedToOpener();
    await user.click(screen.getByRole("button", { name: "Buka dialog" }));
    await screen.findByRole("region", { name: "Pengguna" });
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
    await user.click(level("Struktur Organisasi", "Lihat"));
    await reason(user, "Tugas berkurang");
    await user.click(await button("Simpan Hak Akses"));
    await user.click(await button("Cabut Hak Akses"));
    await waitFor(() => expect(server.replaceRoleKeysFn.mock.calls[1]?.[0].data.body.version).toBe(6));
});

test("a save that takes a right from holders asks first; Batal sends nothing and keeps the draft (FF08, DS-O06)", async () => {
    server.replaceRoleKeysFn.mockResolvedValue({ ...record, keys: [], version: 6 });
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    await user.click(await button("Simpan Hak Akses"));
    within(await question(3)).getByText("Orang yang memegang HR · Manager langsung kehilangan hak yang dicabut.");
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
    await user.click(await button("Batal"));
    noQuestion();
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
    expect(chosen("Struktur Organisasi")).toBe("Tidak Ada");
    expect(document.activeElement).toBe(await button("Simpan Hak Akses")); // DS-A07
    await user.click(await button("Simpan Hak Akses"));
    await user.dblClick(await button("Cabut Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(server.replaceRoleKeysFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, id: JABATAN, body: { keys: [], reason: "duty_removed", version: 5 } },
    });
    await closedToOpener(); // after the question too
});

test("a save that gives one right and takes another asks too (FF08)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, keys: ["tree:see", "tree:erase"] });
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    await user.click(tick("Hapus permanen"));
    await reason(user, "Lainnya");
    await user.click(await button("Simpan Hak Akses"));
    await question(3);
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("without a holder, a save that takes a right asks nothing (DS-M03)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, people_count: 0, holders: [] });
    server.replaceRoleKeysFn.mockResolvedValue({ ...record, keys: [], people_count: 0, holders: [], version: 6 });
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    await user.click(await button("Simpan Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    noQuestion();
    expect(server.replaceRoleKeysFn).toHaveBeenCalledOnce();
});

test("somebody who received the role while the page is open counts, although its version stays (FF08)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, people_count: 0, holders: [] });
    const { user, queryClient } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    server.getRoleFn.mockResolvedValue({ ...record, people_count: 1 });
    await act(() => queryClient.invalidateQueries());
    await user.click(await button("Simpan Hak Akses"));
    await question(1);
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("a save that takes a right reads the role again, so a holder that the page does not know counts (FF08)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, people_count: 0, holders: [] });
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    server.getRoleFn.mockResolvedValue({ ...record, people_count: 1 });
    await user.click(await button("Simpan Hak Akses"));
    await question(1);
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("Batal returns the focus to the button, although a browser drops it from a disabled one (DS-A07)", async () => {
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    server.getRoleFn.mockImplementation(async () => {
        screen.getByRole("textbox", { name: "Cari modul atau hak akses" }).focus(); // happy-dom cannot blur a disabled button
        return record;
    });
    await user.click(await button("Simpan Hak Akses"));
    await question(3);
    await user.click(await button("Batal"));
    await waitFor(async () => expect(document.activeElement).toBe(await button("Simpan Hak Akses")));
});

test("a role that changed before such a save shows the banner; nothing is asked or sent (DS-M09, FD11)", async () => {
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    server.getRoleFn.mockResolvedValue({ ...record, keys: ["tree:see", "tree:edit"], version: 9 });
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("status")).textContent).toContain("Data ini sudah berubah.");
    await button("Simpan Hak Akses"); // no longer busy
    noQuestion();
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
    expect(chosen("Struktur Organisasi")).toBe("Tidak Ada");
});

test("when that read fails, the form says so, keeps the draft, and can try again (FF06)", async () => {
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    server.getRoleFn.mockRejectedValueOnce(
        failure({ status: 500, code: "internal", message: "Terjadi kendala di sistem. Coba lagi." }),
    );
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("alert")).textContent).toBe("Terjadi kendala di sistem. Coba lagi.");
    noQuestion();
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
    expect(chosen("Struktur Organisasi")).toBe("Tidak Ada");
    await user.click(await button("Simpan Hak Akses"));
    await question(3);
});

test("without a network that read fails at once, and the form does not wait (DS-M04)", async () => {
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    onlineManager.setOnline(false);
    server.getRoleFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Tidak tersambung." }));
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("alert")).textContent).toBe("Tidak tersambung.");
    expect((await button("Simpan Hak Akses")).disabled).toBe(false);
});

test("the reasons are the ones of the copy table", async () => {
    const { user } = await open();
    await user.click(screen.getByRole("combobox", { name: /^Alasan/ }));
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual([
        "Penyiapan awal",
        "Tugas bertambah",
        "Tugas berkurang",
        "Perbaikan data",
        "Lainnya",
    ]);
});

test("a tick switches the level to Lihat; Tidak Ada clears the ticks (ui.md)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, keys: [] });
    const { user } = await open();
    await user.click(tick("Hapus permanen"));
    expect(chosen("Struktur Organisasi")).toBe("Lihat");
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    expect(tick("Hapus permanen").getAttribute("aria-checked")).toBe("false");
});

test("AC9, AC19: a right that cannot be given shows disabled with its reason (BR9, BR19)", async () => {
    await open();
    expect(tick("Atur hak akses").disabled).toBe(true);
    expect(level("Pengguna", "Kelola").disabled).toBe(true);
    expect(level("Pengguna", "Lihat").disabled).toBe(false);
    expect(screen.getAllByText("Anda tidak memiliki hak ini, jadi Anda tidak dapat memberikannya.")).toHaveLength(2);
});

test("AC8: the own Jabatan is text only, and says why (BR8)", async () => {
    server.getRoleFn.mockResolvedValue({ ...record, is_own: true });
    await open();
    screen.getByText("Anda tidak dapat mengubah hak akses Anda sendiri.");
    expect(screen.queryByRole("radio")).toBeNull();
    expect(screen.queryByRole("checkbox")).toBeNull();
    expect(screen.queryByRole("combobox")).toBeNull();
    missing("Simpan Hak Akses");
    part("Struktur Organisasi").getByText("Lihat");
    screen.getByText("3 orang memegang Jabatan ini");
});

test("a reader sees text without the message of the own Jabatan (FS12, DS-O03)", async () => {
    await open(["organization:read"]);
    expect(screen.queryByRole("radio")).toBeNull();
    expect(screen.queryByText("Anda tidak dapat mengubah hak akses Anda sendiri.")).toBeNull();
    missing("Simpan Hak Akses");
    screen.getByRole("textbox", { name: "Cari modul atau hak akses" });
    await button("Tutup");
});

test("a refused save stays in the form as a message (AC8, AC9, FF06)", async () => {
    server.replaceRoleKeysFn.mockRejectedValue(
        failure({ status: 403, code: "permission_denied", message: "Anda tidak memiliki akses untuk tindakan ini." }),
    );
    const { user } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    await reason(user, "Lainnya");
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("alert")).textContent).toBe("Anda tidak memiliki akses untuk tindakan ini.");
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
});

test("an old version shows the banner and keeps the draft (FD11, DS-M09)", async () => {
    server.replaceRoleKeysFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user, queryClient, refresh } = await open();
    refresh.mockImplementation((...changed) =>
        changed.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    await user.click(level("Struktur Organisasi", "Kelola"));
    await reason(user, "Lainnya");
    server.getRoleFn.mockResolvedValue({ ...record, keys: [], version: 9 });
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("status")).textContent).toContain("Data ini sudah berubah.");
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect(chosen("Struktur Organisasi")).toBe("Tidak Ada");
});

test("a navigation with a changed right asks first (DS-O05)", async () => {
    const { user, router } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    await act(async () => void router.navigate({ to: "/c/$companyId", params: { companyId: COMPANY } }));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Batal"));
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
});

test("Escape and Batal with a draft ask first; without one they close (DS-O05, DS-A07)", async () => {
    const { user } = await open();
    await user.click(await button("Batal"));
    await closed();
    await waitFor(() => expect(document.activeElement?.textContent).toBe("Buka dialog"));
    await user.click(screen.getByRole("button", { name: "Buka dialog" }));
    await screen.findByRole("region", { name: "Pengguna" });
    await user.click(level("Struktur Organisasi", "Kelola"));
    await user.keyboard("{Escape}");
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Batal"));
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
    await user.click(await button("Batal"));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Buang"));
    await closed();
    noQuestion();
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("a lost answer is uncertain, never a failure, and keeps the draft (DS-M07)", async () => {
    server.replaceRoleKeysFn.mockRejectedValue(
        failure({ status: 0, code: "no_connection", message: "Koneksi terputus." }),
    );
    const { user, refresh } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    await reason(user, "Lainnya");
    await user.click(await button("Simpan Hak Akses"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa hak akses dahulu.",
    );
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
    expect(refresh).toHaveBeenCalled();
});

test("AC18: the Group mode names the Company and uses its operations (BR18, DS-HR05)", async () => {
    server.replaceGroupCompanyRoleKeysFn.mockResolvedValue({ ...record, version: 6 });
    const { user } = await openPrepared();
    screen.getByText("Berlaku untuk 1 Perusahaan: PT A. Perubahan berlaku untuk 3 orang setelah disimpan.");
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Penyiapan awal");
    await user.click(await button("Simpan Hak Akses"));
    within(await question(3)).getByText(/^Berlaku untuk 1 Perusahaan: PT A\. Orang yang memegang HR · Manager /);
    expect(server.replaceGroupCompanyRoleKeysFn).not.toHaveBeenCalled();
    await user.click(await button("Cabut Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(server.replaceGroupCompanyRoleKeysFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: group,
            companyId: COMPANY,
            id: JABATAN,
            body: { keys: [], reason: "first_setup", version: 5 },
        },
    });
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
});

test("a Group role has the same dialog with its own operations and texts (BR11)", async () => {
    groupServer.replaceGroupRoleKeysFn.mockResolvedValue({
        ...GROUP_ROLE_RIGHTS,
        keys: ["tree:see", "tree:erase"],
        version: 8,
    });
    const { user, refresh } = await openGroupRole();
    screen.getByRole("dialog", { name: "Hak Akses · HR Pusat" });
    screen.getByText("Hak akses untuk menyiapkan semua Perusahaan. Perubahan berlaku untuk 2 orang setelah disimpan.");
    await user.click(tick("Hapus permanen"));
    await reason(user, "Lainnya");
    await user.click(await button("Simpan Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(groupServer.replaceGroupRoleKeysFn.mock.calls[0]?.[0].data.body).toEqual({
        keys: ["tree:see", "tree:erase"],
        reason: "other",
        version: 7,
    });
    expect(refresh).toHaveBeenCalledWith(["organization", group, "group-roles"]);
    await closedToOpener();
    await user.click(screen.getByRole("button", { name: "Buka dialog" }));
    await screen.findByRole("region", { name: "Pengguna" });
    expect(tick("Hapus permanen").getAttribute("aria-checked")).toBe("true");
});

test("a Group role asks before its holders lose a right (FF08)", async () => {
    groupServer.replaceGroupRoleKeysFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, keys: [], version: 8 });
    const { user } = await openGroupRole();
    await user.click(level("Struktur Organisasi", "Tidak Ada"));
    await reason(user, "Tugas berkurang");
    await user.click(await button("Simpan Hak Akses"));
    within(await question(2)).getByText(/Orang yang memegang HR Pusat langsung kehilangan hak yang dicabut\.$/);
    expect(groupServer.getGroupRoleFn).toHaveBeenCalledTimes(2); // the page, then the save
    expect(groupServer.replaceGroupRoleKeysFn).not.toHaveBeenCalled();
    await user.click(await button("Cabut Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(groupServer.replaceGroupRoleKeysFn).toHaveBeenCalledOnce();
});

test("a Group role shows its holders, as links only with the read right for people (S27, FS12)", async () => {
    const holders = ROLE_RIGHTS.holders;
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, holders });
    const href = () => screen.queryByRole("link", { name: "Budi Santoso" })?.getAttribute("href");
    const found = [];
    for (const held of [GROUP_ROLE_ALL, [...GROUP_ROLE_ALL, "account_setup:read"]]) {
        const { unmount } = await openGroupRole(held);
        screen.getByText("Budi Santoso");
        screen.getByText("dan 1 orang lainnya");
        found.push(href());
        unmount();
    }
    expect(found).toEqual([undefined, `/group/accounts/${holders[0]?.account_id}`]);
});

test("AB5: the system role is text only, without a copy and a save", async () => {
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, is_system: true, people_count: 1 });
    await openGroupRole();
    screen.getByText("Administrator Sistem tidak dapat diubah.");
    screen.getByText("1 orang memegang Role Grup ini", { exact: false });
    expect(screen.queryByRole("radio")).toBeNull();
    expect(screen.queryByRole("combobox")).toBeNull();
    missing("Simpan Hak Akses");
    await button("Tutup");
});

test("a role without a holder says so, and promises no reach", async () => {
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, people_count: 0 });
    await openGroupRole();
    screen.getByText("Belum ada orang yang memegangnya.");
    expect(screen.queryByText(/setelah disimpan/)).toBeNull();
});

const copyChoice = (kind = "Jabatan") =>
    screen.getByRole("combobox", { name: `Sumber salinan: Salin dari ${kind} Lain` });
async function copyFrom(user: User, name: string, kind = "Jabatan") {
    await user.click(copyChoice(kind));
    await user.click(await screen.findByRole("option", { name }));
}
const source: RoleRights = {
    ...record,
    id: SOURCE,
    name: "Direksi · Direktur",
    keys: ["tree:see", "tree:edit", "tree:give", "people:see"],
};
const roleAnswers = () =>
    server.getRoleFn.mockImplementation(async ({ data }) => (data.id === SOURCE ? source : record));

test("a copy loads another Jabatan into the draft and saves nothing (L11)", async () => {
    roleAnswers();
    server.replaceRoleKeysFn.mockResolvedValue({ ...record, version: 6 });
    const { user } = await open();
    await copyFrom(user, "Direksi · Direktur");
    await screen.findByText("Pilihan diganti dengan hak akses Direksi · Direktur. Periksa, lalu simpan.");
    screen.getByText("Tidak ikut disalin, karena Anda tidak memilikinya: Struktur Organisasi: Atur hak akses.");
    expect(chosen("Struktur Organisasi")).toBe("Kelola");
    expect(chosen("Pengguna")).toBe("Lihat");
    expect(tick("Atur hak akses").getAttribute("aria-checked")).toBe("false");
    screen.getByText("+2 ditambahkan");
    expect(server.replaceRoleKeysFn).not.toHaveBeenCalled();
    await reason(user, "Lainnya");
    await user.click(await button("Simpan Hak Akses"));
    await screen.findByText("Hak akses disimpan");
    expect(server.replaceRoleKeysFn.mock.calls[0]?.[0].data.body).toEqual({
        keys: ["tree:see", "tree:edit", "people:see"],
        reason: "other",
        version: 5,
    });
});

test("the panel can open the dialog with the choice of the source open", async () => {
    await renderScreen(`/c/${COMPANY}/organization`, () => <Opener>{jabatan({ copy: true })}</Opener>, COMPANY_ALL);
    await userEvent.setup().click(screen.getByRole("button", { name: "Buka dialog" }));
    await screen.findByRole("option", { name: "Direksi · Direktur" });
    expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Cari jabatan" }));
});

test("a copy in the Group mode reads the Jabatan of that Company only (L11)", async () => {
    server.getGroupCompanyRoleFn.mockImplementation(async ({ data }) => (data.id === SOURCE ? source : record));
    const { user } = await openPrepared();
    await copyFrom(user, "Direksi · Direktur");
    await screen.findByText(/^Pilihan diganti/);
    expect(server.getGroupCompanyRoleFn.mock.calls.at(-1)?.[0].data).toMatchObject({
        companyId: COMPANY,
        id: SOURCE,
    });
    expect(server.getRoleFn).not.toHaveBeenCalled();
    expect(groupServer.getGroupRoleFn).not.toHaveBeenCalled();
});

test("a Group role copies from the other Group roles only (L11)", async () => {
    const other = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee1";
    groupServer.listGroupRolesFn.mockResolvedValue(GROUP_ROLES);
    groupServer.getGroupRoleFn.mockImplementation(async ({ data }) =>
        data.id === other ? { ...GROUP_ROLE_RIGHTS, id: other, keys: ["people:see"] } : GROUP_ROLE_RIGHTS,
    );
    const { user } = await openGroupRole();
    await user.click(copyChoice("Role Grup"));
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual(["Administrator Sistem"]);
    await user.click(screen.getByRole("option", { name: "Administrator Sistem" }));
    await screen.findByText(/^Pilihan diganti dengan hak akses Administrator Sistem\./);
    expect(chosen("Struktur Organisasi")).toBe("Tidak Ada");
    expect(chosen("Pengguna")).toBe("Lihat");
    expect(server.getRoleFn).not.toHaveBeenCalled();
    expect(groupServer.replaceGroupRoleKeysFn).not.toHaveBeenCalled();
});

test("a source that cannot be read says so and keeps the draft (FF06)", async () => {
    server.getRoleFn.mockImplementation(async ({ data }) => {
        if (data.id === SOURCE) throw failure({ status: 500, code: "internal", message: "Terjadi kendala." });
        return record;
    });
    const { user } = await open();
    await copyFrom(user, "Direksi · Direktur");
    expect((await screen.findByRole("alert")).textContent).toBe("Terjadi kendala.");
    expect(chosen("Struktur Organisasi")).toBe("Lihat");
});

test("the own Group role is text only, and says why (BR8)", async () => {
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, is_own: true });
    await openGroupRole();
    screen.getByText("Anda tidak dapat mengubah hak akses Anda sendiri.");
    expect(screen.queryByRole("radio")).toBeNull();
    missing("Simpan Hak Akses");
});

test("a role that cannot be read says so in the dialog, with a new try (DS-M08)", async () => {
    groupServer.getGroupRoleFn.mockRejectedValueOnce(
        failure({ status: 500, code: "internal", message: "Terjadi kendala." }),
    );
    await renderScreen(
        "/group/organization",
        () => <GroupRoleRightsDialog roleId={GROUP_ROLE} onClose={() => {}} />,
        GROUP_ROLE_ALL,
    );
    const user = userEvent.setup();
    await screen.findByText("Terjadi kendala.");
    await user.click(await button("Coba Lagi"));
    await screen.findByRole("dialog", { name: "Hak Akses · HR Pusat" });
});
