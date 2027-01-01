// The Group roles in the chart of the Group (L14): the box of the Group, its panel, and the rights dialog.
import { group } from "@hris/web-core/active-context";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { GROUP_ROLE, GROUP_ROLE_RIGHTS, GROUP_ROLES, JABATAN, STRUCTURE } from "../fake-api";
import * as roleFunctions from "../group-roles.functions";
import * as functions from "../organization.functions";
import { structureSearch } from "../organization.schema";
import * as positions from "../positions.functions";
import { GroupStructurePage } from "./group-structure-page";
import { viewport } from "./structure-fixtures";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
vi.mock("../group-roles.functions");
const server = vi.mocked(functions);
const roles = vi.mocked(roleFunctions);

const STRUCTURE_KEYS = ["organization_setup:read"];
const ROLE_KEYS = ["group_role:read", "group_role:write", "group_role:delete"];
const ALL = [...STRUCTURE_KEYS, ...ROLE_KEYS];
const SYSTEM = GROUP_ROLES[0];
const HR_PUSAT = GROUP_ROLES[1];
const FREE = { ...HR_PUSAT, people_count: 0 };

beforeEach(() => {
    vi.resetAllMocks();
    server.companyOptionsFn.mockResolvedValue([
        { id: COMPANY, label: "PT A", hint: "PTA" },
        { id: OTHER_COMPANY, label: "PT B", hint: "PTB" },
    ]);
    server.getGroupStructureFn.mockResolvedValue(STRUCTURE);
    roles.listGroupRolesFn.mockResolvedValue(GROUP_ROLES);
    roles.getGroupRoleFn.mockResolvedValue(GROUP_ROLE_RIGHTS);
    viewport(1280);
});

function Page() {
    const search = structureSearch.parse(useSearch({ strict: false }));
    const navigate = useNavigate();
    return (
        <GroupStructurePage
            search={search}
            onSearch={(next, replace) => void navigate({ to: ".", search: next, replace })}
        />
    );
}
async function open(query = "", keys = ALL) {
    const view = await renderScreen(`/group/organization${query}`, () => <Page />, keys);
    return { ...view, user: userEvent.setup() };
}
const button = (name: string | RegExp) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const box = () => button("Grup, 2 Perusahaan");
const panel = () => screen.findByRole("dialog", { name: "Grup" });

test("the box of the Group lists its roles with their people, as a Division lists its Jabatan", async () => {
    await open();
    await box();
    await button("Administrator Sistem, 1 orang");
    await button("HR Pusat, 2 orang");
});

test("a role in the box opens the rights dialog by the address, and closing it gives the focus back (L10)", async () => {
    const { user, router } = await open();
    const role = await button("HR Pusat, 2 orang");
    await user.click(role);
    await screen.findByRole("dialog", { name: "Hak Akses · HR Pusat" });
    expect(router.state.location.search).toEqual({ group_role: GROUP_ROLE });
    await user.click(await button("Tutup"));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(router.state.location.search).toEqual({});
    await waitFor(() => expect(document.activeElement).toBe(role));
});

test("a shared address opens the dialog; an id of no role opens none (L5)", async () => {
    const view = await open(`?group_role=${GROUP_ROLE}`);
    await screen.findByRole("dialog", { name: "Hak Akses · HR Pusat" });
    view.unmount();
    roles.getGroupRoleFn.mockClear();
    await open("?group_role=99999999-9999-4999-8999-999999999999");
    await button("HR Pusat, 2 orang");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(roles.getGroupRoleFn).not.toHaveBeenCalled();
});

test("the box opens the panel of the Group, which is URL state; the system role has no action (AB5)", async () => {
    const { user, router } = await open();
    await user.click(await box());
    const found = await panel();
    expect(router.state.location.search).toEqual({ of: "group" });
    within(found).getByText("2 Perusahaan, 2 role");
    within(found).getByRole("heading", { name: "Role Grup" });
    within(found).getByText("Hak akses untuk menyiapkan semua Perusahaan.");
    const rows = await within(found).findAllByRole("listitem");
    expect(rows.map(({ textContent }) => textContent)).toEqual([
        "Administrator Sistem1 orangSemua hak",
        "HR Pusat2 orang3 modulAksiRole ini masih dipegang 2 orang.",
    ]);
    expect(within(found).queryByRole("button", { name: "Aksi Administrator Sistem" })).toBeNull();
});

test("a role in the panel opens the dialog, and closing it leaves the panel", async () => {
    const { user, router } = await open("?of=group");
    await user.click(await within(await panel()).findByRole("button", { name: "HR Pusat" }));
    await screen.findByRole("dialog", { name: "Hak Akses · HR Pusat" });
    expect(router.state.location.search).toEqual({ of: "group", group_role: GROUP_ROLE });
    await user.click(await button("Tutup"));
    await panel();
    expect(router.state.location.search).toEqual({ of: "group" });
});

test("a reader has no action (FS12)", async () => {
    await open("?of=group", [...STRUCTURE_KEYS, "group_role:read"]);
    await within(await panel()).findByRole("button", { name: "HR Pusat" });
    missing("Tambah Role Grup");
    missing(/^Aksi/);
    expect(screen.queryByText("Role ini masih dipegang 2 orang.")).toBeNull();
});

test("with the system role only, the panel says what to add (DS-G06)", async () => {
    roles.listGroupRolesFn.mockResolvedValue([SYSTEM]);
    await open("?of=group");
    await screen.findByText("Belum ada Role Grup lain");
    screen.getByText("Tambahkan role untuk orang yang menyiapkan semua Perusahaan.");
});

test("a new role with a taken name shows it at the field (FF06)", async () => {
    const details = [{ path: "name", code: "taken", message: "x" }];
    roles.addGroupRoleFn.mockRejectedValueOnce(failure({ code: "name_taken", details }));
    roles.addGroupRoleFn.mockResolvedValue(HR_PUSAT);
    const { user, refresh } = await open("?of=group");
    await user.click(await button("Tambah Role Grup"));
    const name = await screen.findByRole("textbox", { name: "Nama" });
    await user.type(name, "HR Pusat");
    await user.click(await button("Tambah"));
    await screen.findByText("Nama ini sudah dipakai di tempat yang sama.");
    screen.getByText("Perbaiki: Nama.");
    await user.type(name, " 2");
    await user.click(await button("Tambah"));
    await screen.findByText("Role Grup disimpan");
    expect(roles.addGroupRoleFn).toHaveBeenLastCalledWith({ data: { context: group, body: { name: "HR Pusat 2" } } });
    expect(refresh).toHaveBeenCalledWith(["organization", group, "group-roles"]);
});

test("Ubah Nama sends the version that the person saw (FD11)", async () => {
    roles.renameGroupRoleFn.mockResolvedValue(HR_PUSAT);
    const { user } = await open("?of=group");
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Ubah Nama" }));
    await screen.findByRole("dialog", { name: "Ubah Nama Role Grup" });
    await user.type(await screen.findByRole("textbox", { name: "Nama" }), " B");
    await user.click(await button("Simpan"));
    await screen.findByText("Role Grup disimpan");
    expect(roles.renameGroupRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: GROUP_ROLE, body: { name: "HR Pusat B", version: 7 } },
    });
});

test("Hapus of a role in use is disabled and says why, like a Jabatan", async () => {
    const { user } = await open("?of=group");
    await user.click(await button("Aksi HR Pusat"));
    const item = await screen.findByRole("menuitem", { name: "Hapus" });
    expect(item.getAttribute("aria-disabled")).toBe("true");
    const reason = document.getElementById(item.getAttribute("aria-describedby") ?? "");
    expect(reason?.textContent).toBe("Role ini masih dipegang 2 orang.");
});

test("AC15: a delete asks first, and a refused one says by how many (FF08)", async () => {
    roles.listGroupRolesFn.mockResolvedValueOnce([SYSTEM, FREE]);
    roles.removeGroupRoleFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user, refresh, queryClient } = await open("?of=group");
    refresh.mockImplementation(() => void queryClient.invalidateQueries({ queryKey: ["organization", group] }));
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Hapus" }));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus role HR Pusat?" });
    within(dialog).getByText("Tindakan ini tidak dapat dibatalkan.");
    expect(roles.removeGroupRoleFn).not.toHaveBeenCalled();
    await user.click(await button("Hapus"));
    await waitFor(() => expect(screen.getByRole("alert").textContent).toBe("Role ini masih dipegang 2 orang."));
});

test("after a delete the focus goes to the title of the list (DS-A07)", async () => {
    roles.listGroupRolesFn.mockResolvedValueOnce([SYSTEM, FREE]).mockResolvedValue([SYSTEM]);
    roles.removeGroupRoleFn.mockResolvedValue(undefined);
    const { user, refresh, queryClient } = await open("?of=group");
    refresh.mockImplementation(() => void queryClient.invalidateQueries({ queryKey: ["organization", group] }));
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Hapus" }));
    await user.click(await button("Hapus"));
    await screen.findByText("Role Grup dihapus");
    const title = within(await panel()).getByRole("heading", { name: "Role Grup" });
    await waitFor(() => expect(document.activeElement).toBe(title));
});

test("a lost answer of a delete is uncertain, never a failure (DS-M07)", async () => {
    roles.listGroupRolesFn.mockResolvedValue([SYSTEM, FREE]);
    roles.removeGroupRoleFn.mockRejectedValue(failure({ status: 0, code: "no_connection", message: "Putus." }));
    const { user, refresh } = await open("?of=group");
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Hapus" }));
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa daftar Role Grup dahulu.",
    );
    expect(refresh).toHaveBeenCalledWith(["organization", group, "group-roles"]);
});

test("a read of the roles that fails stays in the box of the Group, with Coba Lagi", async () => {
    roles.listGroupRolesFn.mockRejectedValue(failure({ status: 500, code: "internal", message: "Kendala." }));
    const { user } = await open();
    await screen.findByText(/^Kendala\./);
    await button("PT A, 2 divisi · 2 jabatan");
    roles.listGroupRolesFn.mockResolvedValue(GROUP_ROLES);
    await user.click(await button("Coba Lagi"));
    await button("HR Pusat, 2 orang");
});

test("below md the box of the Group stands above the list of the Companies", async () => {
    viewport(375);
    await open();
    await button("HR Pusat, 2 orang");
    await box();
});

test("without a Company the box of the Group and its roles still show", async () => {
    server.companyOptionsFn.mockResolvedValue([]);
    await open();
    await screen.findByText("Belum ada Perusahaan");
    await button("HR Pusat, 2 orang");
});

test("a chart of one chosen Company has no box of the Group", async () => {
    await open(`?company=${COMPANY}`);
    await button("HR, 1 jabatan · 3 orang");
    missing("HR Pusat, 2 orang");
});

test("without the right for the structure: the box of the Group only, and no request that it refuses (S27)", async () => {
    await open(`?company=${COMPANY}&tab=positions&of=${COMPANY}&role=${JABATAN}`, ["group_role:read"]);
    await button("HR Pusat, 2 orang");
    await button("Grup");
    expect(screen.queryByRole("tab")).toBeNull();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
    missing(/^Perusahaan:/);
    missing("Tambah Divisi");
    expect(screen.queryByRole("link", { name: "Salin dari Perusahaan Lain" })).toBeNull();
    expect(server.companyOptionsFn).not.toHaveBeenCalled();
    expect(server.getGroupStructureFn).not.toHaveBeenCalled();
    expect(positions.listPositionsFn).not.toHaveBeenCalled();
});

test("without the right for the Group roles: no roles in the box, and no request for them", async () => {
    await open(`?of=group&group_role=${GROUP_ROLE}`, STRUCTURE_KEYS);
    await button("PT A, 2 divisi · 2 jabatan");
    screen.getByText("Grup", { selector: "p" });
    screen.getByText("2 Perusahaan");
    expect(screen.queryByRole("dialog")).toBeNull();
    missing(/^Grup/);
    missing(/^HR Pusat/);
    expect(roles.listGroupRolesFn).not.toHaveBeenCalled();
    expect(roles.getGroupRoleFn).not.toHaveBeenCalled();
});
