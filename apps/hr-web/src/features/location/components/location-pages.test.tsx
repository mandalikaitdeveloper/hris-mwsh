// The routes of a Location on the real route tree: gates, loaders, not-found, and back links. Only server functions and the
// map engine (WebGL) are fakes. The flows with a dialog are in `location-page.test.tsx`: a Radix layer in a render of the
// whole document never settles.
import { createQueryClient } from "@hris/web-core/query-client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { createPageSession } from "#/components/layout/page-session";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { companyOptionsFn } from "#/features/organization/organization.functions";
import { routeTree } from "#/routeTree.gen";
import { session } from "../../../../test/frame";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure } from "../../../../test/screen";
import { LOCATION, RECORD } from "../fake-api";
import { IMPORT, importOf } from "../import/fake-api";
import * as importFunctions from "../import/import.functions";
import * as functions from "../location.functions";
import type { createLocationMap } from "../map/map-engine";

const app = vi.hoisted(() => ({ keys: [] as string[], groupKeys: [] as string[] }));
const engine = vi.hoisted(() => ({
    made: [] as Parameters<typeof createLocationMap>[1][],
    update: vi.fn(),
}));

vi.mock("../location.functions");
vi.mock("../import/import.functions");
vi.mock("#/features/organization/organization.functions");
vi.mock("#/features/company/company.functions");
vi.mock("#/lib/app-info", () => ({ appInfoFn: async () => ({ name: "Contoh HR", environment: "production" }) }));
vi.mock("#/features/session/current-session.functions", () => ({
    currentSessionFn: async () => session({ group_keys: app.groupKeys }),
}));
vi.mock("#/features/session/sign-in.functions", () => ({ liveSessionFn: async () => true }));
vi.mock("#/features/session/context-rights.functions", () => ({
    contextRightsFn: async () => ({ permissions: app.keys, references: [] }),
}));
vi.mock("#/features/session/start.functions", () => ({
    sidebarFn: async () => ({ collapsed: false }),
    saveSidebarFn: vi.fn(),
    rememberContextFn: vi.fn(async () => {}),
    startFn: vi.fn(),
}));
vi.mock("../map/map.functions", () => ({ mapStyleFn: async () => ({ styleUrl: "https://peta.contoh/style.json" }) }));
vi.mock("../map/map-engine", () => ({
    createLocationMap: (_box: HTMLElement, options: Parameters<typeof createLocationMap>[1]) => {
        engine.made.push(options);
        queueMicrotask(options.onReady);
        return { update: engine.update, remove: vi.fn() };
    },
}));

const server = vi.mocked(functions);
const imports = vi.mocked(importFunctions);
const OWN = ["location:read", "location:write", "location:delete"];
const GROUP = ["location_setup:read", "location_setup:write", "location_setup:delete"];
const OWN_LIST = `/c/${COMPANY}/locations`;
const GROUP_LIST = "/group/locations";
const own = (rest: string) => `${OWN_LIST}/${rest}`;
const grouped = (rest: string, companyId = OTHER_COMPANY) => `${GROUP_LIST}/${companyId}/${rest}`;
const gone = () => failure({ status: 404, code: "not_found", message: "Tidak ada." });

beforeEach(() => {
    vi.clearAllMocks();
    engine.made.length = 0;
    app.keys = OWN;
    app.groupKeys = GROUP;
    for (const read of [server.getLocationFn, server.getGroupLocationFn]) read.mockResolvedValue(RECORD);
    for (const list of [server.listLocationsFn, server.listGroupLocationsFn])
        list.mockResolvedValue({ items: [], next_cursor: null });
    vi.mocked(companyOptionsFn).mockResolvedValue([{ id: OTHER_COMPANY, label: "PT Contoh Dua", hint: "PTB" }]);
});

async function open(...addresses: string[]) {
    const queryClient = createQueryClient(() => {});
    const router = createRouter({
        routeTree,
        context: { queryClient, pageSession: createPageSession(queryClient) },
        history: createMemoryHistory({ initialEntries: addresses }),
        defaultErrorComponent: RouteError,
        defaultNotFoundComponent: NotFoundPage,
        scrollRestoration: true, // as in `router.tsx`
    });
    await act(() => router.load());
    render(
        <QueryClientProvider client={queryClient}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    );
    return { router, user: userEvent.setup() };
}
const heading = (name: string) => screen.findByRole("heading", { level: 1, name });
const field = (name: string | RegExp) => screen.getByRole<HTMLInputElement>("textbox", { name });
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const refused = () => screen.findByRole("heading", { name: "Anda tidak memiliki akses ke halaman ini" });
const map = () => waitFor(() => expect(engine.made.length).toBeGreaterThan(0));
const title = (name: string) => waitFor(() => expect(document.title).toBe(name));

describe("the head in the Group mode", () => {
    test.each([grouped("new"), grouped(LOCATION)])("%s names the Company", async (path) => {
        await open(path);
        await screen.findByText("PT Contoh Dua");
        expect(companyOptionsFn).toHaveBeenCalledWith(
            expect.objectContaining({ data: { context: { kind: "group" }, ids: [OTHER_COMPANY] } }),
        );
    });

    test.each([grouped("new"), grouped(LOCATION)])(
        "%s says that the name of the Company failed, and Coba Lagi asks again (FU04)",
        async (path) => {
            vi.mocked(companyOptionsFn).mockRejectedValue(
                failure({ status: 503, code: "unavailable", message: "Nama belum dapat." }),
            );
            const { user } = await open(path);
            expect((await screen.findByRole("alert")).textContent).toContain("Nama belum dapat.");
            vi.mocked(companyOptionsFn).mockResolvedValue([{ id: OTHER_COMPANY, label: "PT Contoh Dua", hint: "PTB" }]);
            await user.click(await button("Coba Lagi"));
            await screen.findByText("PT Contoh Dua");
            expect(screen.queryByRole("alert")).toBeNull();
        },
    );

    test.each([own("new"), own(LOCATION)])("%s reads no Company option in the Company mode", async (path) => {
        await open(path);
        await screen.findByRole("heading", { level: 1 });
        expect(screen.queryByText("PT Contoh Dua")).toBeNull();
        expect(companyOptionsFn).not.toHaveBeenCalled();
    });
});

describe("the route of a new Location", () => {
    test.each([own("new"), grouped("new")])("%s opens the empty form with the map, and names the tab", async (path) => {
        await open(path);
        await heading("Tambah Lokasi");
        await map();
        expect(engine.made[0]).toMatchObject({ view: { point: null, radius: null, readOnly: false } });
        screen.getByRole("button", { name: "Tambah" });
        screen.getByText("© OpenStreetMap");
        await title("Tambah Lokasi · Contoh HR");
    });

    test.each([own("new"), grouped("new")])("%s refuses a person without the write right", async (path) => {
        app.keys = ["location:read"];
        app.groupKeys = ["location_setup:read"];
        await open(path);
        await refused();
        expect(screen.queryByRole("button", { name: "Tambah" })).toBeNull();
    });

    test.each([
        ["a text that is no id", grouped("new", "abc")],
        ["a Company that does not exist", grouped("new")],
    ])("the Group mode shows the not-found page for %s", async (_, path) => {
        server.listGroupLocationsFn.mockRejectedValue(gone());
        await open(path);
        await heading("Halaman tidak ditemukan");
        expect(screen.queryByRole("button", { name: "Tambah" })).toBeNull();
    });
});

describe("the route of one Location", () => {
    test.each([own(LOCATION), grouped(LOCATION)])("%s shows the record with its point on the map", async (path) => {
        await open(path);
        await heading(RECORD.name);
        await map();
        expect(engine.made[0]).toMatchObject({
            view: { point: { latitude: -6.2, longitude: 106.8 }, radius: 100, readOnly: false },
        });
        await title("Lokasi · Contoh HR"); // no name in the tab
    });

    test("a point from the map fills the form", async () => {
        await open(own(LOCATION));
        await heading(RECORD.name);
        await map();
        act(() => engine.made[0]?.onPoint({ latitude: -7.5, longitude: 110.25 }));
        expect(field("Latitude").value).toBe("-7.500000");
        expect(field("Longitude").value).toBe("110.250000");
    });

    test("a reader sees the text and a map without a movable pin", async () => {
        app.keys = ["location:read"];
        await open(own(LOCATION));
        await heading(RECORD.name);
        await map();
        expect(engine.made[0]).toMatchObject({ view: { readOnly: true } });
        expect(screen.queryByRole("textbox")).toBeNull();
    });

    test.each([own(LOCATION), grouped(LOCATION)])("%s refuses a person without the read right", async (path) => {
        app.keys = [];
        app.groupKeys = ["location_setup:write"];
        server.getLocationFn.mockRejectedValue(failure({ status: 403, code: "permission_denied" }));
        server.getGroupLocationFn.mockRejectedValue(failure({ status: 403, code: "permission_denied" }));
        await open(path);
        await refused();
    });

    test.each([
        ["an unknown id", own(LOCATION)],
        ["an unknown id in the Group mode", grouped(LOCATION)],
        ["a text that is no id", own("abc")],
        ["a Company that is no id", grouped(LOCATION, "abc")],
    ])("%s shows the not-found page, not an error", async (_, path) => {
        server.getLocationFn.mockRejectedValue(gone());
        server.getGroupLocationFn.mockRejectedValue(gone());
        await open(path);
        await heading("Halaman tidak ditemukan");
        expect(screen.queryByRole("button", { name: "Coba Lagi" })).toBeNull();
    });

    test("a failed read offers Coba Lagi", async () => {
        server.getLocationFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
        const { user } = await open(own(LOCATION));
        const retry = await button("Coba Lagi");
        server.getLocationFn.mockResolvedValue(RECORD);
        await user.click(retry);
        await heading(RECORD.name);
    });

    test.each([
        [own(LOCATION), OWN_LIST],
        [grouped(LOCATION), `${GROUP_LIST}?company=${OTHER_COMPANY}`],
        [own("new"), OWN_LIST],
        [grouped("new"), `${GROUP_LIST}?company=${OTHER_COMPANY}`],
    ])("%s goes back to %s", async (path, list) => {
        await open(path);
        expect((await screen.findByRole("link", { name: "Kembali" })).getAttribute("href")).toBe(list);
    });

    test.each([own(LOCATION), grouped(LOCATION)])("%s keeps the entry Lokasi of the menu active", async (path) => {
        await open(path);
        await heading(RECORD.name);
        const entry = screen.getAllByRole("link", { name: "Lokasi" })[0];
        expect(entry?.getAttribute("aria-current")).toBe("page");
    });
});

// The router keeps the position of a box by its place in the DOM, and the next page has a box at the same place.
test("a new page of a Location starts at the top, not where the page before it was scrolled", async () => {
    const { router } = await open(own(LOCATION));
    await heading(RECORD.name);
    const box = () => document.querySelector("[data-scroll-restoration-id]") as HTMLElement;
    const first = box();
    first.scrollTop = 500;
    first.dispatchEvent(new Event("scroll", { bubbles: true }));
    await act(() => router.navigate({ to: "/c/$companyId/locations/new", params: { companyId: COMPANY } }));
    await heading("Tambah Lokasi");
    expect(box().scrollTop).toBe(0);
});

describe("the routes of the import (ui.md → Import)", () => {
    const IMPORT_KEYS = [...OWN, "location:import"];
    const GROUP_IMPORT_KEYS = [...GROUP, "location_setup:import"];
    beforeEach(() => {
        app.keys = IMPORT_KEYS;
        app.groupKeys = GROUP_IMPORT_KEYS;
        for (const columns of [imports.listImportColumnsFn, imports.listGroupImportColumnsFn])
            columns.mockResolvedValue([]);
        for (const read of [imports.getImportFn, imports.getGroupImportFn]) read.mockResolvedValue(importOf());
        for (const upload of [imports.uploadImportFn, imports.uploadGroupImportFn])
            upload.mockResolvedValue(importOf());
    });

    test.each([
        ["company", `${OWN_LIST}/import`],
        ["group", `${GROUP_LIST}/import`],
    ])("%s: the upload page opens, and the Group mode needs no Company", async (_mode, address) => {
        await open(address);
        expect(await screen.findByRole("heading", { level: 1, name: "Impor Lokasi" })).toBeDefined();
        expect(screen.getByRole("button", { name: "Periksa Berkas" })).toBeDefined();
    });

    test.each([
        ["company", `${OWN_LIST}/import/${IMPORT}`],
        ["group", `${GROUP_LIST}/import/${IMPORT}`],
    ])("%s: a reload of a run shows its step", async (_mode, address) => {
        await open(address);
        expect(await screen.findByRole("button", { name: "Impor 8 Baris" })).toBeDefined();
    });

    test.each([
        ["company", `${OWN_LIST}/import`],
        ["company run", `${OWN_LIST}/import/${IMPORT}`],
        ["group", `${GROUP_LIST}/import`],
        ["group run", `${GROUP_LIST}/import/${IMPORT}`],
    ])("%s: an address without the right is the no-permission page (FS12)", async (_mode, address) => {
        app.keys = OWN;
        app.groupKeys = GROUP;
        await open(address);
        expect(await screen.findByRole("heading", { name: "Anda tidak memiliki akses ke halaman ini" })).toBeDefined();
        expect(imports.getImportFn).not.toHaveBeenCalled();
        expect(imports.listImportColumnsFn).not.toHaveBeenCalled();
        expect(imports.listGroupImportColumnsFn).not.toHaveBeenCalled();
    });

    test.each([`${OWN_LIST}/import/tidak-ada`, `${GROUP_LIST}/import/tidak-ada`])(
        "%s is the not-found page",
        async (address) => {
            await open(address);
            expect(await screen.findByRole("heading", { name: "Halaman tidak ditemukan" })).toBeDefined();
            expect(imports.getImportFn).not.toHaveBeenCalled();
        },
    );

    test("an upload opens the page of its run", async () => {
        const { router, user } = await open(`${OWN_LIST}/import`);
        await screen.findByRole("heading", { level: 1, name: "Impor Lokasi" });
        const input = screen.getByLabelText("Berkas CSV", { selector: "input" });
        await user.upload(input, new File(["x"], "a.csv", { type: "text/csv" }));
        await user.click(screen.getByRole("button", { name: "Periksa Berkas" }));
        await waitFor(() => expect(router.state.location.pathname).toBe(`${OWN_LIST}/import/${IMPORT}`));
    });

    test.each([
        ["company", OWN_LIST, `${OWN_LIST}/import`],
        ["group without a Company", GROUP_LIST, `${GROUP_LIST}/import`],
    ])("%s: the list shows Impor with the key, with the address of the wizard (AC21)", async (_mode, list, address) => {
        await open(list);
        // The list page cannot be left in this render: happy-dom never settles there. The browser run clicks it.
        expect((await screen.findByRole("link", { name: "Impor" })).getAttribute("href")).toBe(address);
    });

    test.each([
        ["company", OWN_LIST],
        ["group", GROUP_LIST],
    ])("%s: without the key the list has no Impor", async (_mode, list) => {
        app.keys = OWN;
        app.groupKeys = GROUP;
        await open(list);
        await screen.findByRole("heading", { level: 1, name: "Lokasi" });
        expect(screen.queryByRole("link", { name: "Impor" })).toBeNull();
    });
});
