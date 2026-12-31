import { company } from "@hris/web-core/active-context";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { renderAt, session } from "../../../test/frame";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { startFn } from "#/features/session/start.functions";
import { StartPage } from "#/features/session/components/start-page";
import { CompanyGate, GroupGate } from "./context-gate";
import { SessionContext } from "./session-context";
import { Shell } from "./shell";

vi.mock("#/features/session/context-rights.functions", () => ({
    contextRightsFn: async () => ({ permissions: [], references: [] }),
}));
vi.mock("#/features/session/start.functions", () => ({
    rememberContextFn: vi.fn(async () => {}),
    startFn: vi.fn(async () => ({ signedIn: false })),
}));

type Over = Partial<Parameters<typeof Shell>[0]>;

async function open(path: string, over: Over = {}) {
    const props = {
        session: session(),
        appName: "Contoh HR",
        environment: "production",
        collapsed: false,
        onCollapsedChange: vi.fn(),
        onSignOut: vi.fn(),
        signingOut: false,
        ...over,
    };
    const view = await renderAt(path, () => (
        <SessionContext value={props.session}>
            <Shell {...props}>{over.children ?? <p>isi halaman</p>}</Shell>
        </SessionContext>
    ));
    return { ...view, props };
}

const breadcrumb = () => screen.getByTestId("breadcrumb").textContent;

test("the Company shows in the switcher and first in the breadcrumb (DS-HR01)", async () => {
    await open(`/c/${COMPANY}`);
    screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" });
    expect(breadcrumb()).toBe("PT Contoh Satu›Beranda");
    expect(screen.getByRole("link", { name: "Beranda" }).getAttribute("aria-current")).toBe("page");
});

test("a choice of the switcher is a navigation; Grup is an entry only with a Group role (DS-HR02, DS-HR03)", async () => {
    const { router } = await open(`/c/${COMPANY}`, { session: session({ group_keys: ["account_setup:access"] }) });
    await userEvent.click(screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" }));
    screen.getByRole("combobox", { name: "Cari perusahaan" });
    // Each Company shows its initials beside its name (BR8). The Group keeps its icon.
    expect(screen.getAllByRole("option").map((option) => option.textContent)).toEqual([
        "Grup",
        "CSPT Contoh Satu",
        "CDPT Contoh Dua",
    ]);
    await userEvent.click(screen.getByRole("option", { name: "PT Contoh Dua" }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${OTHER_COMPANY}`));
    await userEvent.click(screen.getByRole("button", { name: "Perusahaan: PT Contoh Dua" }));
    await userEvent.click(screen.getByRole("option", { name: "Grup" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/group"));
    expect(breadcrumb()).toBe("Grup›Beranda");
});

test("AC1: the switcher and the breadcrumb show the name of the Group (BR1, DS-HR01)", async () => {
    await open("/group", { session: session({ group_keys: ["account_setup:access"], group_name: "Grup Contoh" }) });
    await userEvent.click(screen.getByRole("button", { name: "Perusahaan: Grup Contoh" }));
    expect(screen.getAllByRole("option")[0]?.textContent).toBe("Grup Contoh");
    expect(breadcrumb()).toBe("Grup Contoh›Beranda");
});

test("the switcher shows the logo of a Company, and the initials without one (BR8)", async () => {
    const logo_url = "https://files.test/bucket/logo?signature=1";
    const [first, second] = session().companies;
    // reason: the session of the test has two Companies
    const companies = [{ ...(first as NonNullable<typeof first>), logo_url }, second as NonNullable<typeof second>];
    await open(`/c/${COMPANY}`, { session: session({ companies }) });
    const trigger = screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" });
    expect(trigger.querySelector("img")?.getAttribute("src")).toBe(logo_url);
    await userEvent.click(trigger);
    const pictures = screen.getAllByRole("option").map((option) => option.querySelector("img")?.getAttribute("src"));
    expect(pictures).toEqual([logo_url, undefined]);
});

test.each(["/group", `/group/companies/${COMPANY}`])(
    "D6: %s without a Group role shows no context, and Beranda leads to the start of the person (DS-HR01)",
    async (path) => {
        await open(path);
        expect(breadcrumb()).toBe("");
        screen.getByRole("button", { name: "Perusahaan: Pilih Perusahaan" });
        expect(screen.getByRole("link", { name: "Beranda" }).getAttribute("href")).toBe("/");
    },
);

test("an unknown Company in the address shows no context, and a choice still opens one (DS-HR01)", async () => {
    const { router } = await open("/c/99999999-9999-4999-8999-999999999999");
    expect(breadcrumb()).toBe("");
    expect(screen.getByRole("link", { name: "Beranda" }).getAttribute("aria-current")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Perusahaan: Pilih Perusahaan" }));
    await userEvent.click(screen.getByRole("option", { name: "PT Contoh Dua" }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${OTHER_COMPANY}`));
    expect(breadcrumb()).toBe("PT Contoh Dua›Beranda");
});

test("with one Company an unknown address keeps the plain text of that Company (DS-HR02)", async () => {
    await open("/c/99999999-9999-4999-8999-999999999999", {
        session: session({ companies: [{ id: COMPANY, name: "PT Contoh Satu", logo_url: null }] }),
    });
    within(screen.getAllByTestId("only-choice")[0] as HTMLElement).getByText("PT Contoh Satu"); // reason: it is there
    expect(breadcrumb()).toBe("");
});

test("one entry is plain text, without Grup (DS-HR02)", async () => {
    await open(`/c/${COMPANY}`, {
        session: session({ companies: [{ id: COMPANY, name: "PT Contoh Satu", logo_url: null }] }),
    });
    expect(screen.queryByRole("button", { name: /^Perusahaan/ })).toBeNull();
    // DS-HR01: it stays visible on the dark sidebar, with its icon.
    const [entry] = screen.getAllByTestId("only-choice");
    within(entry as HTMLElement).getByText("PT Contoh Satu"); // reason: it is there
    expect(entry?.className).toContain("text-sidebar-foreground");
    expect(entry?.className).not.toContain("text-foreground");
    expect(
        within(entry as HTMLElement)
            .getByText("CS")
            .closest("[aria-hidden]"),
    ).not.toBeNull(); // reason: the same
});

test("the badge of the environment shows its value outside production only", async () => {
    const { unmount } = await open(`/c/${COMPANY}`, { environment: "staging" });
    screen.getByText("staging");
    unmount();
    await open(`/c/${COMPANY}`);
    expect(screen.queryByText("production")).toBeNull();
});

test("the account menu holds the name, Kode Cadangan, and Keluar (AC51)", async () => {
    const { props } = await open(`/c/${COMPANY}`);
    const [trigger] = screen.getAllByRole("button", { name: /Sari Wulandari/ });
    await userEvent.click(trigger as HTMLElement); // reason: the sidebar comes first
    const menu = screen.getByRole("menu");
    within(menu).getByText("SARI");
    expect(within(menu).getByRole("menuitem", { name: "Kode Cadangan" }).getAttribute("href")).toBe("/recovery-codes");
    await userEvent.click(within(menu).getByRole("menuitem", { name: "Keluar" }));
    expect(props.onSignOut).toHaveBeenCalledOnce();
});

test("the foot of the sidebar shows the name and the username", async () => {
    await open(`/c/${COMPANY}`);
    const [foot] = screen.getAllByRole("button", { name: /Sari Wulandari/ });
    within(foot as HTMLElement).getByText("Sari Wulandari"); // reason: the sidebar comes first
    within(foot as HTMLElement).getByText("sari"); // reason: the same
});

test("without a username the foot shows the name only", async () => {
    await open(`/c/${COMPANY}`, { session: session({ username: "" }) });
    const [foot] = screen.getAllByRole("button", { name: /Sari Wulandari/ });
    expect(foot?.textContent).toBe("SWSari Wulandari");
});

test("a navigation puts the focus on the title of the new page (DS-A07)", async () => {
    const { router } = await open(`/c/${COMPANY}`, { children: <h1 tabIndex={-1}>Judul</h1> });
    await act(() => router.navigate({ to: "/c/$companyId", params: { companyId: OTHER_COMPANY } }));
    expect(document.activeElement?.textContent).toBe("Judul");
});

test("a navigation closes the Sheet and puts the focus on the title of the new page (DS-A07)", async () => {
    // The same route for both addresses: the frame stays mounted, as in the app.
    const { router } = await open(`/c/${COMPANY}`, { children: <h1 tabIndex={-1}>Judul</h1> });
    await userEvent.click(screen.getByRole("button", { name: "Buka menu" }));
    await act(() => router.navigate({ to: "/c/$companyId", params: { companyId: OTHER_COMPANY } }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await new Promise((done) => setTimeout(done, 100)); // past the focus return of the closing Sheet
    expect(document.activeElement?.textContent).toBe("Judul");
});

test("below lg the sidebar opens in a Sheet from the menu button (DS-L03)", async () => {
    await open(`/c/${COMPANY}`);
    await userEvent.click(screen.getByRole("button", { name: "Buka menu" }));
    const sheet = screen.getByRole("dialog", { name: "Menu" });
    within(sheet).getByRole("link", { name: "Beranda" });
    within(sheet).getByRole("button", { name: "Tutup" });
});

test("the button and Ctrl+B or Cmd+B collapse the sidebar", async () => {
    const { props } = await open(`/c/${COMPANY}`);
    await userEvent.click(screen.getByRole("button", { name: "Ciutkan menu" }));
    await userEvent.keyboard("{Control>}b{/Control}");
    await userEvent.keyboard("{Meta>}b{/Meta}");
    expect(vi.mocked(props.onCollapsedChange).mock.calls).toEqual([[true], [true], [true]]);
});

test("a collapsed sidebar offers to widen it", async () => {
    const { props } = await open(`/c/${COMPANY}`, { collapsed: true });
    await userEvent.click(screen.getByRole("button", { name: "Lebarkan menu" }));
    expect(props.onCollapsedChange).toHaveBeenCalledWith(false);
});

async function page(path: string, ui: () => React.ReactNode, over = session()) {
    await renderAt(path, () => <SessionContext value={over}>{ui()}</SessionContext>);
}

test("the start page greets and shows the button of the employee app only when it is open (AC49)", async () => {
    await page(`/c/${COMPANY}`, () => <StartPage mode="company" />);
    screen.getByRole("heading", { level: 1, name: "Selamat datang, Sari Wulandari" });
    await screen.findByText("Belum ada menu untuk perusahaan ini");
    screen.getByText("Menu akan tampil di sini setelah tersedia untuk akun Anda.");
    expect(screen.getByRole("link", { name: "Buka Aplikasi Karyawan" }).getAttribute("href")).toBe(
        "http://localhost:3202/switch",
    );
});

test("no button of the employee app without an Employee (AC49)", async () => {
    await page(`/c/${COMPANY}`, () => <StartPage mode="company" />, session({ employee_app_url: null }));
    expect(screen.queryByRole("link", { name: "Buka Aplikasi Karyawan" })).toBeNull();
});

test("the Group page says Grup beside its title (DS-HR05)", async () => {
    await page("/group", () => <StartPage mode="group" />);
    screen.getByText("Grup");
    screen.getByText("Belum ada menu untuk Grup");
    screen.getByRole("heading", { level: 1, name: "Beranda Grup" });
    screen.getByText("Siapkan Grup dan setiap Perusahaan di sini.");
});

test.each([["99999999-9999-4999-8999-999999999999"], ["not-an-id"]])(
    "a Company that the Account may not use shows the not-found page: %s (DS-HR06)",
    async (id) => {
        await page(`/c/${id}`, () => (
            <CompanyGate companyId={id}>
                <p>isi perusahaan</p>
            </CompanyGate>
        ));
        screen.getByRole("heading", { level: 1, name: "Halaman tidak ditemukan" });
        expect(screen.queryByText("isi perusahaan")).toBeNull();
    },
);

test("an own Company shows its page and writes the cookie of the last one (AC47)", async () => {
    const { rememberContextFn } = await import("#/features/session/start.functions");
    await page(`/c/${COMPANY}`, () => (
        <CompanyGate companyId={COMPANY}>
            <p>isi perusahaan</p>
        </CompanyGate>
    ));
    screen.getByText("isi perusahaan");
    expect(rememberContextFn).toHaveBeenCalledWith({
        data: { context: { kind: "company", companyId: COMPANY } },
    });
});

test("the Group mode is refused without a Group role", async () => {
    await page("/group", () => (
        <GroupGate>
            <p>isi grup</p>
        </GroupGate>
    ));
    screen.getByRole("heading", { level: 1, name: "Anda tidak memiliki akses ke halaman ini" });
    expect(screen.queryByText("isi grup")).toBeNull();
});

test("Kode Cadangan in the account menu is a navigation inside the app, without a new load", async () => {
    const { router } = await open(`/c/${COMPANY}`);
    const [trigger] = screen.getAllByRole("button", { name: /Sari Wulandari/ });
    await userEvent.click(trigger as HTMLElement); // reason: the sidebar comes first
    await userEvent.click(within(screen.getByRole("menu")).getByRole("menuitem", { name: "Kode Cadangan" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/recovery-codes"));
});

test("on a page without a context, a choice of the switcher opens that context (DS-HR01)", async () => {
    vi.mocked(startFn).mockResolvedValueOnce({ signedIn: true, context: company(OTHER_COMPANY) });
    const { router } = await open("/recovery-codes");
    await userEvent.click(await screen.findByRole("button", { name: "Perusahaan: PT Contoh Dua" }));
    await userEvent.click(screen.getByRole("option", { name: "PT Contoh Satu" }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${COMPANY}`));
});

test("the writes of the last context run in the order of the visits, so the later one wins (BR34)", async () => {
    const { rememberContextFn } = await import("#/features/session/start.functions");
    const write = vi.mocked(rememberContextFn);
    write.mockClear();
    const answer: { first?: () => void } = {};
    write.mockImplementationOnce(() => new Promise<void>((resolve) => (answer.first = resolve)));
    const queries = new QueryClient();
    const visit = (companyId: string) => (
        <QueryClientProvider client={queries}>
            <SessionContext value={session()}>
                <CompanyGate companyId={companyId}>
                    <p>isi</p>
                </CompanyGate>
            </SessionContext>
        </QueryClientProvider>
    );
    const view = render(visit(COMPANY));
    await waitFor(() => expect(write).toHaveBeenCalledTimes(1));
    view.rerender(visit(OTHER_COMPANY));
    await act(async () => {});
    expect(write).toHaveBeenCalledTimes(1); // the second one waits
    await act(async () => answer.first?.());
    await waitFor(() => expect(write).toHaveBeenCalledTimes(2));
    expect(write).toHaveBeenLastCalledWith({ data: { context: { kind: "company", companyId: OTHER_COMPANY } } });
});
