import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { companyOptionsFn } from "#/features/organization/organization.functions";
import { ACCOUNT, COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../account.functions";
import type { Person } from "../account.server";
import {
    GROUP_PERSON,
    GROUP_ROLE,
    HR_MANAGER,
    HR_STAFF,
    OTHER_GROUP_ROLE,
    OWN_PERSON,
    PERSON,
    PROFILE,
    TOKEN,
} from "../fake-people";
import { PersonPage } from "./person-page";

vi.mock("../account.functions");
vi.mock("#/features/organization/organization.functions");
const server = vi.mocked(functions);
const own = company(COMPANY);
const THIRD = "44444444-4444-4444-8444-444444444444";
const LINK = { url: `http://localhost:3202/access#${TOKEN}`, purpose: "reset" } as const;

beforeEach(() => {
    vi.resetAllMocks();
    server.getPersonFn.mockResolvedValue(OWN_PERSON);
    server.getGroupPersonFn.mockResolvedValue(GROUP_PERSON);
    const roles = [
        { id: HR_MANAGER, label: "HR · Manager" },
        { id: HR_STAFF, label: "HR · Staff" },
    ];
    server.roleOptionsFn.mockResolvedValue(roles);
    server.companyRoleOptionsFn.mockResolvedValue(roles);
    server.groupRoleOptionsFn.mockResolvedValue([
        { id: GROUP_ROLE, label: "HR Pusat" },
        { id: OTHER_GROUP_ROLE, label: "HR Bantu" },
    ]);
    vi.mocked(companyOptionsFn).mockResolvedValue([
        { id: COMPANY, label: "PT Contoh Satu", hint: "PTA" },
        { id: THIRD, label: "PT Contoh Tiga", hint: "PTC" },
    ]);
});

const ALL = ["read", "write", "access", "reset_factor"];

async function open(context: ActiveContext = own, person?: Person, actions = ALL) {
    const inGroup = context.kind === "group";
    if (person) (inGroup ? server.getGroupPersonFn : server.getPersonFn).mockResolvedValue(person);
    const id = person?.id ?? PERSON;
    const path = inGroup ? `/group/accounts/${id}` : `/c/${COMPANY}/accounts/${id}`;
    const keys = actions.map((action) => `${inGroup ? "account_setup" : "account"}:${action}`);
    const view = await renderScreen(path, () => <PersonPage context={context} id={id} />, keys);
    view.refresh.mockImplementation((...changed) =>
        changed.forEach((queryKey) => void view.queryClient.invalidateQueries({ queryKey })),
    );
    await screen.findByRole("heading", { level: 1 });
    return { ...view, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const field = (name: string) => screen.findByRole<HTMLInputElement>("textbox", { name });
async function choose(user: User, name: RegExp, option: string | RegExp) {
    await user.click(await screen.findByRole("combobox", { name }));
    await user.click(await screen.findByRole("option", { name: option }));
}
const dialog = (name: string) => screen.findByRole("alertdialog", { name });

test("AC17: the page of a Company shows its own Jabatan and names nothing of the Group (BR17)", async () => {
    await open();
    screen.getByRole("heading", { level: 1, name: "Budi Santoso" });
    screen.getByText("bud");
    screen.getByText("Aktif");
    expect(screen.getByRole("link", { name: "Kembali" }).getAttribute("href")).toBe(`/c/${COMPANY}/accounts`);
    expect((await field("Nama")).value).toBe("Budi Santoso");
    expect((await field("Email")).value).toBe("budi@contoh.test");
    screen.getByText("HR · Manager");
    expect(screen.queryByRole("heading", { name: "Role Grup" })).toBeNull();
    expect(document.body.textContent).not.toContain("PT Contoh Dua");
    missing("Beri Jabatan"); // one Jabatan per Company (BR10)
    missing("Lainnya");
});

test("a save sends what changed, and the next one sends the new version (FD11, DS-O04)", async () => {
    server.changePersonFn.mockImplementation(async ({ data }) => {
        const person = { ...OWN_PERSON, ...data.body, version: data.body.version + 1 };
        server.getPersonFn.mockResolvedValue(person);
        const { group_role: _role, roles: _roles, ...profile } = person;
        return profile;
    });
    const { user } = await open();
    expect((await button("Simpan")).disabled).toBe(true);
    await user.type(await field("Nama"), " Jaya");
    await user.click(await button("Simpan"));
    await screen.findByText("Pengguna disimpan");
    screen.getByRole("heading", { level: 1, name: "Budi Santoso Jaya" });
    await user.clear(await field("Email"));
    await user.click(await button("Simpan"));
    const bodies = () => server.changePersonFn.mock.calls.map(([{ data }]) => data.body);
    await waitFor(() =>
        expect(bodies()).toEqual([
            { name: "Budi Santoso Jaya", version: 5 },
            { email: "", version: 6 },
        ]),
    );
    expect(screen.queryByText(/Data ini sudah berubah/)).toBeNull();
});

test("the name of an Employee is text and says where it comes from (DS-O03)", async () => {
    await open(own, { ...OWN_PERSON, name_from_employee: true });
    screen.getByText("Nama ini berasal dari data karyawan.");
    expect(screen.queryByRole("textbox", { name: "Nama" })).toBeNull();
    await field("Email");
});

test("AB6: a refused change of the name in a Company says who can help, and nothing else (BR17)", async () => {
    server.changePersonFn.mockRejectedValue(failure({ status: 403, code: "permission_denied", message: "Umum." }));
    const { user } = await open();
    await user.type(await field("Nama"), " X");
    await user.click(await button("Simpan"));
    expect((await screen.findByRole("alert")).textContent).toBe("Akses orang ini diatur oleh HR Grup.");
    expect((await field("Nama")).value).toBe("Budi Santoso X");
});

test("AB6: the same text for a Jabatan, a link, and the end of the access in a Company", async () => {
    const refused = failure({ status: 403, code: "permission_denied", message: "Umum." });
    server.giveRoleFn.mockRejectedValue(refused);
    server.takeRoleFn.mockRejectedValue(refused);
    server.issueLinkFn.mockRejectedValue(refused);
    server.endAccessFn.mockRejectedValue(refused);
    const { user } = await open();
    const says = async () => {
        const alerts = await screen.findAllByRole("alert");
        expect(alerts.at(-1)?.textContent).toBe("Akses orang ini diatur oleh HR Grup.");
    };
    await user.click(await button("Buat Tautan"));
    await says();
    await user.click(await button("Akhiri Semua Akses"));
    await user.click(
        within(await dialog("Akhiri semua akses Budi Santoso?")).getByRole("button", { name: "Akhiri Semua Akses" }),
    );
    await says();
    await user.click(await button("Batal"));
    await user.click(await button("Keluarkan dari PT Contoh Satu"));
    await user.click(await button("Keluarkan"));
    await says();
    await user.click(await button("Batal"));
    await user.click(await button("Ubah Jabatan di PT Contoh Satu"));
    await choose(user, /^Jabatan/, "HR · Staff");
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Simpan" }));
    await says();
});

test("AC10: Ubah replaces the Jabatan of the Company, without a reason (BR10)", async () => {
    server.giveRoleFn.mockImplementation(async () => {
        const [role] = OWN_PERSON.roles;
        const changed = { ...(role as (typeof OWN_PERSON.roles)[0]), role_id: HR_STAFF, role_name: "HR · Staff" }; // reason: it has one
        server.getPersonFn.mockResolvedValue({ ...OWN_PERSON, roles: [changed], version: 6 });
        return { id: HR_STAFF, name: "HR · Staff", version: 6 };
    });
    const { user } = await open();
    await user.click(await button("Ubah Jabatan di PT Contoh Satu"));
    const sheet = await screen.findByRole("dialog", { name: "Ubah Jabatan" });
    within(sheet).getByText("Lengkapi: Jabatan.");
    expect(within(sheet).queryByRole("combobox", { name: /Alasan/ })).toBeNull();
    await user.click(within(sheet).getByRole("combobox", { name: /^Jabatan/ }));
    // The present Jabatan is no choice.
    await screen.findByRole("option", { name: "HR · Staff" });
    expect(screen.queryByRole("option", { name: "HR · Manager" })).toBeNull();
    await user.click(screen.getByRole("option", { name: "HR · Staff" }));
    await user.click(within(sheet).getByRole("button", { name: "Simpan" }));
    await screen.findByText("Jabatan disimpan");
    expect(server.giveRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, id: PERSON, body: { role_id: HR_STAFF, version: 5 } },
    });
    await screen.findByText("HR · Staff");
});

test("two role changes in a row each send the version of the last answer, and a draft stays without a banner", async () => {
    let version = 5;
    server.giveCompanyRoleFn.mockImplementation(async () => ({ id: HR_STAFF, name: "HR · Staff", version: ++version }));
    server.giveGroupRoleFn.mockImplementation(async () => ({
        id: OTHER_GROUP_ROLE,
        name: "HR Bantu",
        version: ++version,
    }));
    const { user, refresh } = await open(group);
    refresh.mockImplementation(() => {}); // the answers alone must be enough
    await user.type(await field("Nama"), " Draf");
    await user.click(await button("Ubah Jabatan di PT Contoh Satu"));
    const sheet = () => screen.findByRole("dialog");
    within(await sheet()).getByText("Berlaku untuk 1 Perusahaan: PT Contoh Satu.");
    within(await sheet()).getByText("Lengkapi: Jabatan, Alasan.");
    await choose(user, /^Jabatan/, "HR · Staff");
    await choose(user, /^Alasan/, "Tugas bertambah");
    await user.click(within(await sheet()).getByRole("button", { name: "Simpan" }));
    await screen.findByText("Jabatan disimpan");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await user.click(await button("Ubah Role Grup"));
    await choose(user, /^Role Grup/, "HR Bantu");
    await choose(user, /^Alasan/, "Lainnya");
    await user.click(within(await sheet()).getByRole("button", { name: "Simpan" }));
    await screen.findByText("Role Grup disimpan");
    expect(server.giveCompanyRoleFn.mock.calls[0]?.[0].data).toEqual({
        context: group,
        id: PERSON,
        company_id: COMPANY,
        body: { role_id: HR_STAFF, reason: "duty_added", version: 5 },
    });
    expect(server.giveGroupRoleFn.mock.calls[0]?.[0].data.body).toEqual({
        group_role_id: OTHER_GROUP_ROLE,
        reason: "other",
        version: 6,
    });
    expect((await field("Nama")).value).toBe("Budi Santoso Draf");
    expect(screen.queryByText(/Data ini sudah berubah/)).toBeNull();
    server.changeGroupPersonFn.mockResolvedValue({ ...PROFILE, name: "Budi Santoso Draf", version: 8 });
    await user.click(await button("Simpan"));
    await waitFor(() =>
        expect(server.changeGroupPersonFn.mock.calls[0]?.[0].data.body).toEqual({
            name: "Budi Santoso Draf",
            version: 7,
        }),
    );
});

test("AC10: Beri Jabatan in the Group offers the Companies without one, and another Company empties the Jabatan", async () => {
    server.giveCompanyRoleFn.mockResolvedValue({ id: HR_STAFF, name: "HR · Staff", version: 6 });
    const { user } = await open(group);
    await user.click(await button("Beri Jabatan"));
    await screen.findByText("Lengkapi: Perusahaan, Jabatan, Alasan.");
    expect(screen.queryByRole("combobox", { name: /^Jabatan/ })).toBeNull(); // it needs its Company first
    await user.click(await screen.findByRole("combobox", { name: /^Perusahaan/ }));
    await screen.findByRole("option", { name: /PT Contoh Tiga/ });
    expect(screen.queryByRole("option", { name: /PT Contoh Satu/ })).toBeNull();
    await user.click(screen.getByRole("option", { name: /PT Contoh Tiga/ }));
    await choose(user, /^Jabatan/, "HR · Staff");
    await choose(user, /^Alasan/, "Penyiapan awal");
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Simpan" }));
    await screen.findByText("Jabatan disimpan");
    expect(server.giveCompanyRoleFn.mock.calls[0]?.[0].data).toMatchObject({
        company_id: THIRD,
        body: { role_id: HR_STAFF, reason: "first_setup", version: 5 },
    });
});

test("Keluarkan in the Group asks for a reason, then the page reads the person again (BR18, FF08)", async () => {
    const [, second] = GROUP_PERSON.roles;
    server.takeCompanyRoleFn.mockImplementation(async () => {
        server.getGroupPersonFn.mockResolvedValue({
            ...GROUP_PERSON,
            roles: [second as (typeof GROUP_PERSON.roles)[0]], // reason: the person has two
            version: 6,
        });
    });
    server.takeGroupRoleFn.mockResolvedValue(undefined);
    const { user } = await open(group);
    await user.click(await button("Keluarkan dari PT Contoh Satu"));
    const asked = await dialog("Keluarkan Budi Santoso dari PT Contoh Satu?");
    within(asked).getByText("Orang ini langsung kehilangan akses ke Perusahaan tersebut.");
    expect(within(asked).getByRole<HTMLButtonElement>("button", { name: "Keluarkan" }).disabled).toBe(true);
    await choose(user, /^Alasan/, "Tugas berkurang");
    await user.click(await button("Keluarkan"));
    await screen.findByText("Budi Santoso dikeluarkan");
    expect(server.takeCompanyRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: PERSON, company_id: COMPANY, version: 5, reason: "duty_removed" },
    });
    expect(screen.queryByText("PT Contoh Satu")).toBeNull();
    await waitFor(() => expect(document.activeElement?.textContent).toBe("Jabatan")); // DS-A07
    await user.click(await button("Keluarkan dari Role Grup"));
    const next = await dialog("Keluarkan Budi Santoso dari Role Grup HR Pusat?");
    within(next).getByText(/Orang ini langsung kehilangan akses ke mode Grup\./);
    await choose(user, /^Alasan/, "Lainnya");
    await user.click(await button("Keluarkan"));
    await waitFor(() => expect(server.takeGroupRoleFn.mock.calls[0]?.[0].data.version).toBe(6));
});

test("a person without an Employee leaves the Company with the Jabatan, so the list opens (BR17)", async () => {
    server.takeRoleFn.mockImplementation(async () => {
        server.getPersonFn.mockRejectedValue(failure({ status: 404, code: "not_found" }));
    });
    const { user, router } = await open();
    await user.click(await button("Keluarkan dari PT Contoh Satu"));
    await user.click(await button("Keluarkan"));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${COMPANY}/accounts`));
    expect(server.takeRoleFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own, id: PERSON, version: 5 } });
});

test("an Employee without a Jabatan can get one again", async () => {
    await open(own, { ...OWN_PERSON, name_from_employee: true, roles: [] });
    screen.getByText("Belum ada Jabatan");
    await button("Beri Jabatan");
});

test("AB5: the system role is text, without an action (BR26 of auth)", async () => {
    const group_role = { id: GROUP_ROLE, name: "Administrator Sistem", is_system: true };
    await open(group, { ...GROUP_PERSON, group_role });
    screen.getByText("Administrator Sistem");
    screen.getByText("Administrator Sistem tidak dapat diubah.");
    missing("Ubah Role Grup");
    missing("Keluarkan dari Role Grup");
});

test("BR8: the own page is text and says why", async () => {
    await open(group, { ...GROUP_PERSON, id: ACCOUNT });
    screen.getByText("Anda tidak dapat mengubah akses Anda sendiri.");
    expect(screen.queryByRole("textbox")).toBeNull();
    for (const name of ["Simpan", "Beri Jabatan", "Ubah Role Grup", "Buat Tautan", "Akhiri Semua Akses", "Lainnya"])
        missing(name);
});

test("a closed Account only loses roles", async () => {
    await open(group, { ...GROUP_PERSON, access_state: "closed" });
    screen.getByText("Ditutup");
    expect(screen.queryByRole("textbox")).toBeNull();
    for (const name of ["Beri Jabatan", "Ubah Role Grup", "Buat Tautan", "Akhiri Semua Akses", "Lainnya"])
        missing(name);
    await button("Keluarkan dari PT Contoh Satu");
    await button("Keluarkan dari Role Grup");
});

test("a reader sees text and no action (FS12)", async () => {
    await open(group, { ...GROUP_PERSON, email: null }, ["read"]);
    screen.getByText("Belum diisi");
    expect(screen.queryAllByRole("textbox")).toHaveLength(0);
    for (const name of ["Simpan", "Beri Jabatan", "Buat Tautan", "Akhiri Semua Akses", "Lainnya"]) missing(name);
});

test("a new link shows once with its own lifetime, and stays out of every cache and the address (FS11, FS14)", async () => {
    const stored = vi.spyOn(Storage.prototype, "setItem");
    server.issueGroupLinkFn.mockResolvedValue(LINK);
    const { user, queryClient, router } = await open(group);
    screen.getByText("Tautan baru menggantikan tautan sebelumnya.");
    await user.click(await button("Buat Tautan"));
    const shown = await dialog("Kirim tautan ini ke Budi Santoso");
    within(shown).getByText("Tautan hanya tampil sekali dan berlaku 1 jam.");
    within(shown).getByText(LINK.url);
    const states = [...queryClient.getQueryCache().getAll(), ...queryClient.getMutationCache().getAll()];
    expect(JSON.stringify(states.map(({ state }) => state)) + router.state.location.href).not.toContain(TOKEN);
    expect(stored).not.toHaveBeenCalled(); // in no storage of the browser
    stored.mockRestore();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(document.body.textContent).not.toContain(TOKEN);
});

test("a refused link in the Group says that the person holds a right that the user cannot give", async () => {
    server.issueGroupLinkFn.mockRejectedValue(failure({ status: 403, code: "permission_denied", message: "Umum." }));
    const { user } = await open(group);
    await user.click(await button("Buat Tautan"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Anda tidak dapat membuat tautan untuk orang ini, karena ia memiliki hak akses yang tidak dapat Anda berikan.",
    );
});

const LINK_ENDED =
    "Bila haknya bertambah, tautan yang belum dipakai tidak berlaku lagi. Buat tautan baru bila orang ini belum memiliki kata sandi.";
async function giveStaff(user: User, context: ActiveContext) {
    await user.click(await button("Ubah Jabatan di PT Contoh Satu"));
    await choose(user, /^Jabatan/, "HR · Staff");
    if (context.kind === "group") await choose(user, /^Alasan/, "Tugas bertambah");
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Simpan" }));
    await screen.findByText("Jabatan disimpan");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
}

test.each([
    ["Company", own, OWN_PERSON],
    ["Group", group, GROUP_PERSON],
])(
    "a new Jabatan in the %s ends an unused link, and the section says so until a new link",
    async (_, context, base) => {
        const given = { id: HR_STAFF, name: "HR · Staff", version: 6 };
        server.giveRoleFn.mockResolvedValue(given);
        server.giveCompanyRoleFn.mockResolvedValue(given);
        server.issueLinkFn.mockResolvedValue({ ...LINK, purpose: "activate" });
        server.issueGroupLinkFn.mockResolvedValue({ ...LINK, purpose: "activate" });
        const { user } = await open(context, { ...base, access_state: "no_password" });
        expect(screen.queryByText(LINK_ENDED)).toBeNull();
        await giveStaff(user, context);
        const section = screen.getByRole("heading", { name: "Tautan Akses" }).parentElement as HTMLElement; // reason: it has one
        within(section).getByText(LINK_ENDED);
        await user.click(await button("Buat Tautan"));
        await dialog("Kirim tautan ini ke Budi Santoso");
        expect(screen.queryByText(LINK_ENDED)).toBeNull();
    },
);

test("a new Group role ends an unused link too; a refused new link keeps the text", async () => {
    server.giveGroupRoleFn.mockResolvedValue({ id: OTHER_GROUP_ROLE, name: "HR Bantu", version: 6 });
    server.issueGroupLinkFn.mockRejectedValue(failure({ status: 403, code: "permission_denied", message: "Umum." }));
    const { user } = await open(group, { ...GROUP_PERSON, access_state: "no_password" });
    await user.click(await button("Ubah Role Grup"));
    await choose(user, /^Role Grup/, "HR Bantu");
    await choose(user, /^Alasan/, "Lainnya");
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Simpan" }));
    await screen.findByText(LINK_ENDED);
    await user.click(await button("Buat Tautan"));
    await screen.findByRole("alert");
    screen.getByText(LINK_ENDED);
});

test("a new Jabatan of a person with a password says nothing about a link", async () => {
    server.giveRoleFn.mockResolvedValue({ id: HR_STAFF, name: "HR · Staff", version: 6 });
    const { user } = await open();
    await giveStaff(user, own);
    expect(screen.queryByText(LINK_ENDED)).toBeNull();
});

test("the end of all access asks first; a lost answer asks for a repeat (FF08, DS-M07)", async () => {
    server.endGroupAccessFn.mockRejectedValueOnce(failure({ status: 0, code: "no_connection" }));
    server.endGroupAccessFn.mockResolvedValueOnce(undefined);
    const { user } = await open(group);
    await user.click(await button("Akhiri Semua Akses"));
    const asked = await dialog("Akhiri semua akses Budi Santoso?");
    within(asked).getByText(/Orang ini langsung keluar dari semua perangkat dan harus masuk lagi\./);
    expect(server.endGroupAccessFn).not.toHaveBeenCalled();
    const go = within(asked).getByRole("button", { name: "Akhiri Semua Akses" });
    await user.click(go);
    expect((await within(asked).findByRole("alert")).textContent).toBe(
        "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan.",
    );
    await user.click(go);
    await screen.findByText("Semua akses diakhiri");
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
});

test("the reset of the second factor stands in Lainnya, asks first, and needs its own right (S14, FF08)", async () => {
    server.resetFactorFn.mockResolvedValue(undefined);
    const { user, unmount } = await open(group);
    await user.click(await button("Lainnya"));
    await user.click(await screen.findByRole("menuitem", { name: "Atur Ulang Verifikasi" }));
    const asked = await dialog("Atur ulang verifikasi Budi Santoso?");
    expect(server.resetFactorFn).not.toHaveBeenCalled();
    await user.click(within(asked).getByRole("button", { name: "Atur Ulang Verifikasi" }));
    await screen.findByText("Verifikasi diatur ulang");
    expect(server.resetFactorFn).toHaveBeenCalledExactlyOnceWith({ data: { context: group, id: PERSON } });
    unmount();
    await open(group, undefined, ["read", "write", "access"]);
    missing("Lainnya");
});

test("a name that changed elsewhere shows the banner and keeps the draft (FD11, DS-M09)", async () => {
    server.changePersonFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user } = await open();
    await user.type(await field("Nama"), " A");
    server.getPersonFn.mockResolvedValue({ ...OWN_PERSON, name: "Budi Diubah", version: 9 });
    await user.click(await button("Simpan"));
    await screen.findByText(/Data ini sudah berubah/);
    expect((await field("Nama")).value).toBe("Budi Santoso A");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect((await field("Nama")).value).toBe("Budi Diubah");
});

test("a lost answer of a save is uncertain (DS-M07)", async () => {
    server.changePersonFn.mockRejectedValue(failure({ status: 503, code: "unavailable" }));
    const { user } = await open();
    await user.type(await field("Nama"), " A");
    await user.click(await button("Simpan"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa data Pengguna ini dahulu.",
    );
});
