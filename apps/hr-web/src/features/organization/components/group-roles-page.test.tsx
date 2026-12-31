import { group } from "@hris/web-core/active-context";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { failure, renderScreen } from "../../../../test/screen";
import { GROUP_ROLE, GROUP_ROLES } from "../fake-api";
import * as functions from "../group-roles.functions";
import { GroupRolesPage } from "./group-roles-page";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
vi.mock("../group-roles.functions");
const server = vi.mocked(functions);
const ALL = ["read", "write", "delete"].map((action) => `group_role:${action}`);

beforeEach(() => {
    vi.resetAllMocks();
    server.listGroupRolesFn.mockResolvedValue(GROUP_ROLES);
});

async function open(keys = ALL) {
    const view = await renderScreen("/group/roles", () => <GroupRolesPage />, keys);
    await screen.findByRole("heading", { level: 1, name: "Role Grup" });
    return { ...view, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const cells = (name: RegExp) =>
    within(screen.getByRole("row", { name }))
        .getAllByRole("cell")
        .slice(0, 3)
        .map(({ textContent }) => textContent);

test("each role shows its people and its rights; the system role holds every right and has no action (AB5)", async () => {
    await open();
    await screen.findByText("HR Pusat");
    expect(cells(/^Administrator Sistem/)).toEqual(["Administrator Sistem", "1", "Semua hak"]);
    expect(cells(/^HR Pusat/)).toEqual(["HR Pusat", "2", "3 modul"]);
    missing("Aksi Administrator Sistem");
    await button("Aksi HR Pusat");
    expect(screen.getByRole("link", { name: "HR Pusat" }).getAttribute("href")).toBe(`/group/roles/${GROUP_ROLE}`);
});

test("a reader has no action (FS12)", async () => {
    await open(["group_role:read"]);
    await screen.findByText("HR Pusat");
    missing("Tambah Role Grup");
    missing(/^Aksi/);
});

test("with the system role only, the page says what to add (DS-G06)", async () => {
    server.listGroupRolesFn.mockResolvedValue([GROUP_ROLES[0]]);
    await open();
    await screen.findByText("Belum ada Role Grup lain");
    screen.getByText("Tambahkan role untuk orang yang menyiapkan semua Perusahaan.");
    screen.getByText("Administrator Sistem");
});

test("a new role with a taken name shows it at the field (FF06)", async () => {
    const details = [{ path: "name", code: "taken", message: "x" }];
    server.addGroupRoleFn.mockRejectedValueOnce(failure({ code: "name_taken", details }));
    server.addGroupRoleFn.mockResolvedValue(GROUP_ROLES[1]);
    const { user, refresh } = await open();
    await user.click(await button("Tambah Role Grup"));
    const name = await screen.findByRole("textbox", { name: "Nama" });
    await user.type(name, "HR Pusat");
    await user.click(await button("Tambah"));
    await screen.findByText("Nama ini sudah dipakai di tempat yang sama.");
    screen.getByText("Perbaiki: Nama.");
    await user.type(name, " 2");
    await user.click(await button("Tambah"));
    await screen.findByText("Role Grup disimpan");
    expect(server.addGroupRoleFn).toHaveBeenLastCalledWith({ data: { context: group, body: { name: "HR Pusat 2" } } });
    expect(refresh).toHaveBeenCalledWith(["organization", group, "group-roles"]);
});

test("Ubah Nama sends the version that the person saw (FD11)", async () => {
    server.renameGroupRoleFn.mockResolvedValue(GROUP_ROLES[1]);
    const { user } = await open();
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Ubah Nama" }));
    await screen.findByRole("dialog", { name: "Ubah Nama Role Grup" });
    await user.type(await screen.findByRole("textbox", { name: "Nama" }), " B");
    await user.click(await button("Simpan"));
    await screen.findByText("Role Grup disimpan");
    expect(server.renameGroupRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: GROUP_ROLE, body: { name: "HR Pusat B", version: 7 } },
    });
});

test("AC15: a delete asks first, and a held role says by how many (FF08)", async () => {
    server.removeGroupRoleFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user } = await open();
    await user.click(await button("Aksi HR Pusat"));
    await user.click(await screen.findByRole("menuitem", { name: "Hapus" }));
    await screen.findByRole("alertdialog", { name: "Hapus role HR Pusat?" });
    expect(server.removeGroupRoleFn).not.toHaveBeenCalled();
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Role ini masih dipegang 2 orang.");
});
