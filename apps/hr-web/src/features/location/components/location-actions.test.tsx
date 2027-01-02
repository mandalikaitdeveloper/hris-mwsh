import { group } from "@hris/web-core/active-context";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { companyQueries } from "#/features/company/company.queries";
import { RECORD } from "../fake-api";
import * as functions from "../location.functions";
import type { Place } from "../location.mode";
import { locationKeys } from "../location.queries";
import type { LocationRecord } from "../location.server";
import { LocationActions } from "./location-actions";

vi.mock("../location.functions");
const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const WRITE = "location:write";
const DELETE = "location:delete";
const inactive: LocationRecord = { ...RECORD, status: "inactive" };
const onChanged = vi.fn();
const onRemoved = vi.fn();
const askFirst = vi.fn((run: () => void) => run());

beforeEach(() => {
    vi.clearAllMocks();
    server.deactivateLocationFn.mockResolvedValue({ ...inactive, version: 4 });
    server.activateLocationFn.mockResolvedValue({ ...RECORD, version: 4 });
    server.removeLocationFn.mockResolvedValue(undefined);
});

async function open(record: LocationRecord = RECORD, keys = [WRITE, DELETE], place = own) {
    const path = place.mode === "group" ? "/group" : `/c/${COMPANY}`;
    const rights = { permissions: keys, references: [] };
    const view = await renderScreen(
        path,
        () => (
            <LocationActions
                place={place}
                record={record}
                rights={rights}
                askFirst={askFirst}
                onChanged={onChanged}
                onRemoved={onRemoved}
            />
        ),
        keys,
    );
    return { ...view, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const keys = () => [...locationKeys(COMPANY), companyQueries.setup().queryKey];

test("an active Location offers Nonaktifkan and Hapus, each with its right (DS-O03)", async () => {
    await open();
    await button("Nonaktifkan");
    await button("Hapus");
    missing("Aktifkan");
});

test("without the delete right there is no Hapus, without the write right no status action", async () => {
    await open(RECORD, [WRITE]);
    await button("Nonaktifkan");
    missing("Hapus");
});

test("a reader sees no action", async () => {
    await open(RECORD, []);
    missing("Nonaktifkan");
    missing("Hapus");
});

test("AC11: Nonaktifkan asks, sends the version, and refreshes the Locations and the setup (FD10, FD11)", async () => {
    const { user, refresh } = await open();
    await user.click(await button("Nonaktifkan"));
    await screen.findByRole("alertdialog", { name: "Nonaktifkan Outlet Contoh Jakarta?" });
    screen.getByText("Lokasi ini tidak dapat dipilih lagi. Datanya tetap tersimpan.");
    await user.click(await button("Nonaktifkan"));
    await screen.findByText("Lokasi dinonaktifkan");
    expect(server.deactivateLocationFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "company", companyId: COMPANY }, id: RECORD.id, body: { version: 3 } },
    });
    expect(onChanged).toHaveBeenCalledExactlyOnceWith({ ...inactive, version: 4 });
    expect(refresh).toHaveBeenCalledWith(...keys());
    expect(askFirst).toHaveBeenCalledOnce();
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
});

test("Batal closes the dialog and sends nothing", async () => {
    const { user } = await open();
    await user.click(await button("Nonaktifkan"));
    await user.click(await button("Batal"));
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(server.deactivateLocationFn).not.toHaveBeenCalled();
});

test("a draft of the form is asked about before the dialog opens (DS-O05)", async () => {
    askFirst.mockImplementationOnce(() => {});
    const { user } = await open();
    await user.click(await button("Nonaktifkan"));
    expect(screen.queryByRole("alertdialog")).toBeNull();
});

test("a refused Nonaktifkan stays in the dialog, and the page reads again", async () => {
    server.deactivateLocationFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user, refresh } = await open();
    await user.click(await button("Nonaktifkan"));
    await user.click(await button("Nonaktifkan"));
    expect((await screen.findByRole("alert")).textContent).toBe("Sudah diubah.");
    screen.getByRole("alertdialog");
    expect(onChanged).not.toHaveBeenCalled();
    expect(refresh).toHaveBeenCalledWith(...keys());
});

test("Aktifkan has no dialog (DS-M03)", async () => {
    const { user } = await open(inactive);
    missing("Nonaktifkan");
    await user.click(await button("Aktifkan"));
    await screen.findByText("Lokasi diaktifkan");
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(server.activateLocationFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "company", companyId: COMPANY }, id: RECORD.id, body: { version: 3 } },
    });
    expect(onChanged).toHaveBeenCalledExactlyOnceWith({ ...RECORD, version: 4 });
});

test("a refused Aktifkan shows its text at the actions", async () => {
    server.activateLocationFn.mockRejectedValue(failure({ code: "invalid_state", message: "Lokasi ini sudah aktif." }));
    const { user, refresh } = await open(inactive);
    await user.click(await button("Aktifkan"));
    expect((await screen.findByRole("alert")).textContent).toBe("Lokasi ini sudah aktif.");
    expect(refresh).toHaveBeenCalledWith(...keys());
});

test("AC12: Hapus asks, deletes by the version, and tells the caller (BR11)", async () => {
    const { user, refresh } = await open();
    await user.click(await button("Hapus"));
    await screen.findByRole("alertdialog", { name: "Hapus Outlet Contoh Jakarta?" });
    screen.getByText("Lokasi ini dihapus permanen.");
    await user.click(await button("Hapus"));
    await screen.findByText("Lokasi dihapus");
    expect(server.removeLocationFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "company", companyId: COMPANY }, id: RECORD.id, body: { version: 3 } },
    });
    expect(onRemoved).toHaveBeenCalledOnce();
    expect(refresh).toHaveBeenCalledWith(...keys());
});

test("a used Location shows why in the dialog, and nothing closes", async () => {
    server.removeLocationFn.mockRejectedValue(failure({ code: "in_use", message: "x" }));
    const { user } = await open();
    await user.click(await button("Hapus"));
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Lokasi ini sudah dipakai, jadi tidak dapat dihapus. Nonaktifkan saja.",
    );
    expect(onRemoved).not.toHaveBeenCalled();
});

test("the Group mode uses its own right and function", async () => {
    server.removeGroupLocationFn.mockResolvedValue(undefined);
    const { user } = await open(RECORD, ["location_setup:delete"], { mode: "group", companyId: COMPANY });
    missing("Nonaktifkan");
    await user.click(await button("Hapus"));
    await user.click(await button("Hapus"));
    await screen.findByText("Lokasi dihapus");
    expect(server.removeGroupLocationFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, companyId: COMPANY, id: RECORD.id, body: { version: 3 } },
    });
});
