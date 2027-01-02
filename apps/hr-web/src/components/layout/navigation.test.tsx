// The menu of both modes, the switch that keeps the list, and the gate of a page. Only server functions are fakes.
import { company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { createQueryClient } from "@hris/web-core/query-client";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { StartPage } from "#/features/session/components/start-page";
import { contextRightsFn } from "#/features/session/context-rights.functions";
import { renderAt, session } from "../../../test/frame";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { OperationGate } from "./context-gate";
import { SessionContext } from "./session-context";
import { Shell } from "./shell";

vi.mock("#/features/session/context-rights.functions", () => ({ contextRightsFn: vi.fn() }));
vi.mock("#/features/session/start.functions", () => ({
    rememberContextFn: vi.fn(async () => {}),
    startFn: vi.fn(async () => ({ signedIn: false })),
}));

const READ_ALL = session({ group_keys: ["company_setup:read"] });
const rights = vi.mocked(contextRightsFn);
/** The keys of the person in each Company. */
const inCompanies = (keys: Record<string, string[]>) =>
    rights.mockImplementation(async (options) => {
        const { context } = options.data;
        return { permissions: context.kind === "company" ? (keys[context.companyId] ?? []) : [], references: [] };
    });

beforeEach(() => {
    rights.mockReset();
    inCompanies({ [COMPANY]: ["company:read"], [OTHER_COMPANY]: ["company:read"] });
});

const open = (path: string, over = READ_ALL, collapsed = false) =>
    renderAt(path, () => (
        <SessionContext value={over}>
            <Shell
                session={over}
                appName="Contoh HR"
                environment="production"
                collapsed={collapsed}
                onCollapsedChange={() => {}}
                onSignOut={() => {}}
                signingOut={false}
            >
                <p>isi halaman</p>
            </Shell>
        </SessionContext>
    ));

const link = (name: string) => screen.queryByRole("link", { name });
const breadcrumb = () => screen.getByTestId("breadcrumb").textContent;
async function choose(from: string, to: string) {
    await userEvent.click(screen.getByRole("button", { name: `Perusahaan: ${from}` }));
    await userEvent.click(screen.getByRole("option", { name: to }));
}

test("the Group mode shows its setup entry, and only with the read right (FS12, DS-HR05)", async () => {
    const { unmount } = await open("/group");
    expect(link("Perusahaan")?.getAttribute("href")).toBe("/group/companies");
    expect(link("Profil Perusahaan")).toBeNull();
    unmount();
    await open("/group", session({ group_keys: ["account_setup:access"] }));
    expect(link("Beranda")).not.toBeNull();
    expect(link("Perusahaan")).toBeNull();
});

test("a Company shows its own entry, and only with the read right there (FS12)", async () => {
    inCompanies({ [COMPANY]: ["company:read"] });
    const { router } = await open(`/c/${COMPANY}`);
    expect((await screen.findByRole("link", { name: "Profil Perusahaan" })).getAttribute("href")).toBe(
        `/c/${COMPANY}/profile`,
    );
    expect(link("Perusahaan")).toBeNull();
    await act(() => router.navigate({ to: "/c/$companyId", params: { companyId: OTHER_COMPANY } }));
    await waitFor(() => expect(link("Profil Perusahaan")).toBeNull());
});

/** Each group of the menu: its label, then its entries. */
const groups = () =>
    within(screen.getByRole("navigation"))
        .getAllByRole("group")
        .map((part) => [
            document.getElementById(part.getAttribute("aria-labelledby") ?? "")?.textContent,
            ...within(part)
                .getAllByRole("link")
                .map((entry) => entry.textContent),
        ]);

test("the menu stands in groups with a label, in both modes, and Posisi is no entry (DS-L06, S27)", async () => {
    const keys = ["company_setup:read", "organization_setup:read", "account_setup:read", "group_role:read"];
    const { unmount } = await open("/group", session({ group_keys: keys }));
    expect(groups()).toEqual([
        ["Utama", "Beranda", "Perusahaan"],
        ["Organisasi", "Struktur Organisasi"],
        ["Akses", "Pengguna"],
    ]);
    expect(link("Pengguna")?.getAttribute("href")).toBe("/group/accounts");
    unmount();
    inCompanies({ [COMPANY]: ["company:read", "organization:read", "account:read"] });
    await open(`/c/${COMPANY}`);
    await screen.findByRole("link", { name: "Pengguna" });
    expect(groups()).toEqual([
        ["Utama", "Beranda", "Profil Perusahaan"],
        ["Organisasi", "Struktur Organisasi"],
        ["Akses", "Pengguna"],
    ]);
    expect(link("Pengguna")?.getAttribute("href")).toBe(`/c/${COMPANY}/accounts`);
});

test("a group without a visible entry hides (FS12)", async () => {
    await open("/group", session({ group_keys: ["account_setup:read"] }));
    expect(groups()).toEqual([
        ["Utama", "Beranda"],
        ["Akses", "Pengguna"],
    ]);
});

test("the structure entry of the Group opens with the read right for the Group roles too (L14)", async () => {
    await open("/group", session({ group_keys: ["group_role:read"] }));
    expect(groups()).toEqual([
        ["Utama", "Beranda"],
        ["Organisasi", "Struktur Organisasi"],
    ]);
});

test("a collapsed sidebar shows a line in place of each label, and keeps the label for a screen reader", async () => {
    await open("/group", session({ group_keys: ["company_setup:read", "account_setup:read"] }), true);
    expect(groups().map(([label]) => label)).toEqual(["Utama", "Akses"]);
    const lines = screen.getByRole("navigation").querySelectorAll("hr");
    expect(lines).toHaveLength(2);
    expect(screen.getByText("Utama").className).toBe("sr-only");
});

test("an unknown Company asks for no rights and shows no entry (DS-HR06)", async () => {
    await open("/c/99999999-9999-4999-8999-999999999999");
    expect(rights).not.toHaveBeenCalled();
    expect(link("Profil Perusahaan")).toBeNull();
});

test("the active entry is marked, and the breadcrumb names it, also on a detail page (DS-HR01)", async () => {
    await open(`/group/companies/${COMPANY}`);
    expect(link("Perusahaan")?.getAttribute("aria-current")).toBe("page");
    expect(link("Beranda")?.getAttribute("aria-current")).toBeNull();
    // The id in the address belongs to the opened Company. The context stays the Group.
    screen.getByRole("button", { name: "Perusahaan: Grup" });
    expect(breadcrumb()).toBe("Grup›Perusahaan");
});

test("a collapsed sidebar keeps the names of the entries for a screen reader", async () => {
    await open("/group", READ_ALL, true);
    expect(link("Perusahaan")?.querySelector("span")?.className).toBe("sr-only");
});

test("a switch opens the same screen of the other Company (DS-HR04)", async () => {
    const { router } = await open(`/c/${COMPANY}/profile`);
    await choose("PT Contoh Satu", "PT Contoh Dua");
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${OTHER_COMPANY}/profile`));
});

test("a switch opens the start page when the person may not open that screen there (DS-HR04)", async () => {
    inCompanies({ [COMPANY]: ["company:read"] });
    const { router } = await open(`/c/${COMPANY}/profile`);
    await choose("PT Contoh Satu", "PT Contoh Dua");
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${OTHER_COMPANY}`));
});

test("a switch to a mode without that screen opens its start page, without id and search (DS-HR04)", async () => {
    const { router } = await open(`/group/companies/${OTHER_COMPANY}?q=pt`);
    await choose("Grup", "PT Contoh Satu");
    await waitFor(() => expect(router.state.location.href).toBe(`/c/${COMPANY}`));
});

test("the later of two quick switches wins", async () => {
    const third = "44444444-4444-4444-8444-444444444444";
    const companies = [...session().companies, { id: third, name: "PT Contoh Tiga", logo_url: null }];
    let answerFirst = () => {};
    rights.mockImplementation((options) => {
        const answer = { permissions: ["company:read"], references: [] };
        const { context } = options.data;
        if (context.kind === "company" && context.companyId === OTHER_COMPANY)
            return new Promise((resolve) => (answerFirst = () => resolve(answer)));
        return Promise.resolve(answer);
    });
    const { router } = await open(`/c/${COMPANY}/profile`, session({ companies }));
    await choose("PT Contoh Satu", "PT Contoh Dua");
    await choose("PT Contoh Satu", "PT Contoh Tiga");
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${third}/profile`));
    await act(async () => answerFirst());
    expect(router.state.location.pathname).toBe(`/c/${third}/profile`);
});

const gate = (path: string, ui: React.ReactNode, over = session()) =>
    renderAt(
        path,
        () => <SessionContext value={over}>{ui}</SessionContext>,
        createQueryClient(() => {}),
    );

test("a page without its right is refused, and the text names no key (FS01, DS-M08)", async () => {
    inCompanies({});
    await gate(
        `/c/${COMPANY}/profile`,
        <OperationGate context={company(COMPANY)} operation="GET /hr/company">
            <p>isi profil</p>
        </OperationGate>,
    );
    await screen.findByRole("heading", { level: 1, name: "Anda tidak memiliki akses ke halaman ini" });
    expect(screen.queryByText("isi profil")).toBeNull();
    expect(document.body.textContent).not.toContain("company:read");
});

test("a page with its right shows, in both modes", async () => {
    const { unmount } = await gate(
        `/c/${COMPANY}/profile`,
        <OperationGate context={company(COMPANY)} operation="GET /hr/company">
            <p>isi profil</p>
        </OperationGate>,
    );
    await screen.findByText("isi profil");
    unmount();
    await gate(
        "/group/companies",
        <OperationGate context={group} operation="GET /hr/group/companies">
            <p>isi daftar</p>
        </OperationGate>,
        READ_ALL,
    );
    screen.getByText("isi daftar");
});

test("an open reference of the Group mode opens its choice (S27)", async () => {
    const choice = (over: ReturnType<typeof session>) =>
        gate(
            "/group/companies",
            <OperationGate context={group} operation="GET /hr/group/companies/options">
                <p>isi pilihan</p>
            </OperationGate>,
            over,
        );
    const { unmount } = await choice(session({ group_references: ["company"] }));
    screen.getByText("isi pilihan");
    unmount();
    await choice(session());
    expect(screen.queryByText("isi pilihan")).toBeNull();
});

test("rights that did not load show an error, never an empty page (DS-M08)", async () => {
    const cause = { status: 503, code: "unavailable", message: "Belum dapat.", details: [], requestId: "" };
    rights.mockRejectedValue(new AppError(cause));
    await gate(
        `/c/${COMPANY}/profile`,
        <OperationGate context={company(COMPANY)} operation="GET /hr/company">
            <p>isi profil</p>
        </OperationGate>,
    );
    await screen.findByRole("heading", { level: 1, name: "Halaman belum dapat dimuat" });
});

test("a page of a Company that the person may not use asks for no rights and shows nothing (DS-HR06)", async () => {
    await gate(
        "/c/99999999-9999-4999-8999-999999999999/profile",
        <OperationGate context={company("99999999-9999-4999-8999-999999999999")} operation="GET /hr/company">
            <p>isi profil</p>
        </OperationGate>,
    );
    await act(async () => {});
    expect(rights).not.toHaveBeenCalled();
    expect(screen.queryByText("isi profil")).toBeNull();
});

test("the start page links to the menu entries of the person", async () => {
    await gate(`/c/${COMPANY}`, <StartPage mode="company" />);
    expect((await screen.findByRole("link", { name: "Profil Perusahaan" })).getAttribute("href")).toBe(
        `/c/${COMPANY}/profile`,
    );
    expect(screen.queryByText("Belum ada menu untuk perusahaan ini")).toBeNull();
});

test("a page that takes either of two rights opens with one of them, and is closed with neither (L14)", async () => {
    const page = (keys: string[]) =>
        gate(
            "/group/organization",
            <OperationGate
                context={group}
                operation={["GET /hr/group/companies/{company_id}/organization", "GET /hr/group/roles"]}
            >
                <p>isi struktur</p>
            </OperationGate>,
            session({ group_keys: keys }),
        );
    for (const key of ["organization_setup:read", "group_role:read"]) {
        const { unmount } = await page([key]);
        screen.getByText("isi struktur");
        unmount();
    }
    await page(["account_setup:read"]);
    await screen.findByRole("heading", { level: 1, name: "Anda tidak memiliki akses ke halaman ini" });
    expect(screen.queryByText("isi struktur")).toBeNull();
});

test("Lokasi stands below Struktur Organisasi in both modes, and only with its read right (ui.md)", async () => {
    const keys = ["organization_setup:read", "location_setup:read"];
    const { unmount } = await open("/group", session({ group_keys: keys }));
    expect(groups()).toEqual([
        ["Utama", "Beranda"],
        ["Organisasi", "Struktur Organisasi", "Lokasi"],
    ]);
    expect(link("Lokasi")?.getAttribute("href")).toBe("/group/locations");
    unmount();
    inCompanies({ [COMPANY]: ["organization:read", "location:read"] });
    const view = await open(`/c/${COMPANY}`);
    expect((await screen.findByRole("link", { name: "Lokasi" })).getAttribute("href")).toBe(`/c/${COMPANY}/locations`);
    view.unmount();
    inCompanies({ [COMPANY]: ["organization:read"] });
    await open(`/c/${COMPANY}`);
    await screen.findByRole("link", { name: "Struktur Organisasi" });
    expect(link("Lokasi")).toBeNull();
});
