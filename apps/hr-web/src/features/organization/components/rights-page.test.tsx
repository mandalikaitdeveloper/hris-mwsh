import { group } from "@hris/web-core/active-context";
import { onlineManager } from "@tanstack/react-query";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { GROUP_ROLE, GROUP_ROLE_RIGHTS, JABATAN, ROLE_RIGHTS, STRUCTURE } from "../fake-api";
import * as groupRoles from "../group-roles.functions";
import * as functions from "../organization.functions";
import type { RoleRights } from "../organization.server";
import { GroupRoleRightsPage, RoleRightsPage } from "./rights-page";
import { StructurePage } from "./structure-page";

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

async function show(path: string, ui: () => React.ReactNode, held: string[]) {
    const view = await renderScreen(path, ui, held);
    await screen.findByRole("heading", { level: 1 });
    return { ...view, user: userEvent.setup() };
}
const open = (held = COMPANY_ALL) =>
    show(
        `/c/${COMPANY}/organization/roles/${JABATAN}`,
        () => <RoleRightsPage place={{ mode: "company", companyId: COMPANY }} roleId={JABATAN} />,
        held,
    );
const openPrepared = (held = GROUP_ALL) =>
    show(
        `/group/organization/roles/${JABATAN}?company=${COMPANY}`,
        () => <RoleRightsPage place={{ mode: "group", companyId: COMPANY }} roleId={JABATAN} companyName="PT A" />,
        held,
    );
const openGroupRole = (held = GROUP_ROLE_ALL) =>
    show(`/group/roles/${GROUP_ROLE}`, () => <GroupRoleRightsPage roleId={GROUP_ROLE} />, held);

type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const row = (module: string) => within(screen.getByRole("row", { name: new RegExp(`^${module}`) }));
const level = (module: string, name: string) => row(module).getByRole<HTMLButtonElement>("radio", { name });
const tick = (name: string) => row("Struktur Organisasi").getByRole<HTMLButtonElement>("checkbox", { name });
const chosen = (module: string) =>
    row(module)
        .getAllByRole("radio")
        .find((radio) => radio.getAttribute("aria-checked") === "true")
        ?.closest("label")?.textContent;
async function reason(user: User, name: string) {
    await user.click(screen.getByRole("combobox", { name: /^Alasan/ }));
    await user.click(await screen.findByRole("option", { name }));
}
const question = (people: number) =>
    screen.findByRole("alertdialog", { name: `Cabut hak akses dari ${people} orang?` });
const noQuestion = () => expect(screen.queryByRole("alertdialog")).toBeNull();

test("the page shows the name, the people, and the level of each module (AC5, DS-F03)", async () => {
    await open();
    screen.getByRole("heading", { level: 1, name: "HR · Manager" });
    screen.getByText("3 orang memegang Jabatan ini");
    expect(chosen("Struktur Organisasi")).toBe("Lihat");
    expect(chosen("Pengguna")).toBe("Tidak Ada");
    screen.getByText("Budi Santoso");
    screen.getByText("dan 2 orang lainnya");
    expect(screen.getByRole("link", { name: "Kembali" }).getAttribute("href")).toBe(`/c/${COMPANY}/organization`);
    expect((await button("Simpan Hak Akses")).disabled).toBe(true);
    expect(screen.queryByText(/^Lengkapi/)).toBeNull(); // nothing to save yet
    expect(server.getRoleFn).toHaveBeenCalledOnce();
});

test("a holder is a link to the person only with the read right for people, in both modes (S27, FS12)", async () => {
    const href = () => screen.queryByRole("link", { name: "Budi Santoso" })?.getAttribute("href");
    const id = holders[0]?.account_id;
    const views = [
        () => open(COMPANY_ALL),
        () => open([...COMPANY_ALL, "account:read"]),
        () => openPrepared(GROUP_ALL),
        () => openPrepared([...GROUP_ALL, "account_setup:read"]),
    ];
    const found = [];
    for (const show of views) {
        const { unmount } = await show();
        screen.getByText("Budi Santoso");
        found.push(href());
        unmount();
    }
    expect(found).toEqual([undefined, `/c/${COMPANY}/accounts/${id}`, undefined, `/group/accounts/${id}`]);
});

test("a change needs a reason, names its reach, and sends the complete set with its version (BR5, BR13, FD11)", async () => {
    server.replaceRoleKeysFn.mockResolvedValue({ ...record, keys: ["tree:see", "tree:edit"], version: 6 });
    const { user, refresh } = await open();
    await user.click(level("Struktur Organisasi", "Kelola"));
    screen.getByText("Lengkapi: Alasan.");
    screen.getByText("Perubahan langsung berlaku untuk 3 orang.");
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
    // The page stays, and the next save sends the new version.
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
        screen.getByRole("heading", { level: 1 }).focus(); // happy-dom cannot blur a disabled button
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
    missing("Simpan Hak Akses");
    missing("Hapus");
    row("Struktur Organisasi").getByText("Lihat");
});

test("a reader sees text without the message of the own Jabatan (FS12, DS-O03)", async () => {
    await open(["organization:read"]);
    expect(screen.queryByRole("radio")).toBeNull();
    expect(screen.queryByText("Anda tidak dapat mengubah hak akses Anda sendiri.")).toBeNull();
    missing("Simpan Hak Akses");
    missing("Hapus");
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

test("a delete asks first, then opens the structure (FF08)", async () => {
    server.removeRoleFn.mockResolvedValue(undefined);
    const { user, router } = await open();
    await user.click(await button("Hapus"));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus jabatan HR · Manager?" });
    expect(server.removeRoleFn).not.toHaveBeenCalled();
    await user.click(within(dialog).getByRole("button", { name: "Hapus" }));
    await screen.findByText("Jabatan dihapus");
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${COMPANY}/organization`));
});

test("AC18: the Group mode names the Company and uses its operations (BR18, DS-HR05)", async () => {
    server.replaceGroupCompanyRoleKeysFn.mockResolvedValue({ ...record, version: 6 });
    const { user } = await openPrepared();
    screen.getByText("Berlaku untuk 1 Perusahaan: PT A.");
    screen.getByText("Grup");
    expect(screen.getByRole("link", { name: "Kembali" }).getAttribute("href")).toBe(
        `/group/organization?company=${COMPANY}`,
    );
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

test("a Group role has the same editor with its own operations and texts (BR11)", async () => {
    groupServer.replaceGroupRoleKeysFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, version: 8 });
    const { user, refresh } = await openGroupRole();
    screen.getByRole("heading", { level: 1, name: "HR Pusat" });
    screen.getByText("2 orang memegang Role Grup ini");
    expect(screen.getByRole("link", { name: "Kembali" }).getAttribute("href")).toBe("/group/roles");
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

test("the delete dialog of a Group role holds only the texts of the copy table (DS-W10)", async () => {
    const { user } = await openGroupRole();
    await user.click(await button("Hapus"));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus role HR Pusat?" });
    within(dialog).getByText("Tindakan ini tidak dapat dibatalkan.");
});

test("the delete dialog of a Jabatan in the Group mode names its Company (DS-HR05)", async () => {
    const { user } = await openPrepared();
    await user.click(await button("Hapus"));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus jabatan HR · Manager?" });
    within(dialog).getByText(/^Berlaku untuk 1 Perusahaan: PT A\. Hak akses jabatan ini ikut terhapus\./);
});

test("AB5: the system role is text only and has no action", async () => {
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, is_system: true, people_count: 1 });
    await openGroupRole();
    screen.getByText("Administrator Sistem tidak dapat diubah.");
    expect(screen.queryByRole("radio")).toBeNull();
    missing("Hapus");
});

test("a role without a holder says so, and promises no reach", async () => {
    groupServer.getGroupRoleFn.mockResolvedValue({ ...GROUP_ROLE_RIGHTS, people_count: 0 });
    await openGroupRole();
    screen.getByText("Belum ada orang yang memegangnya.");
    expect(screen.queryByText(/^Perubahan langsung/)).toBeNull();
});

test("the structure links each Jabatan to its rights page in the same mode", async () => {
    server.getStructureFn.mockResolvedValue(STRUCTURE);
    await show(
        `/c/${COMPANY}/organization`,
        () => <StructurePage place={{ mode: "company", companyId: COMPANY }} companyName="PT A" />,
        COMPANY_ALL,
    );
    expect((await screen.findByRole("link", { name: "Manager" })).getAttribute("href")).toBe(
        `/c/${COMPANY}/organization/roles/${JABATAN}`,
    );
});
