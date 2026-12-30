import { company } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { createQueryClient } from "@hris/web-core/query-client";
import { QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { RefreshContext } from "#/features/session/use-refresh";
import { COMPANY } from "../../../../test/mock-api";
import * as functions from "../division.functions";
import { divisionSearch } from "../division.schema";
import { DivisionList } from "./division-list";

// In the browser a server function is a network call, so this is the network boundary (FQ03).
vi.mock("../division.functions");
const server = vi.mocked(functions);
const row = { id: "a1", name: "Operasional", status: "active", version: 1, employee_count: 1200 } as const;
const failure = (shape: Partial<AppError>) =>
    new AppError({ status: 409, code: "conflict", message: "Pesan", details: [], requestId: "", ...shape });

beforeEach(() => {
    vi.resetAllMocks();
    server.listDivisionsFn.mockResolvedValue({ items: [row], next_cursor: "next" });
    server.getDivisionFn.mockResolvedValue(row);
});

function setup(permissions = ["division:read", "division:write"]) {
    const onSearch = vi.fn();
    const refresh = vi.fn();
    render(
        <QueryClientProvider client={createQueryClient(() => {})}>
            <RefreshContext value={refresh}>
                <DivisionList
                    context={company(COMPANY)}
                    rights={{ permissions, references: [] }}
                    search={divisionSearch.parse({})}
                    onSearch={onSearch}
                />
            </RefreshContext>
        </QueryClientProvider>,
    );
    return { onSearch, refresh, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole("button", { name });

test("sort and page change the URL, not the rows (FU06)", async () => {
    const { user, onSearch } = setup();
    await user.click(await button("Nama Divisi"));
    expect(onSearch).toHaveBeenLastCalledWith({ sort: "name", dir: "desc", cursor: undefined });
    await user.click(await button("Berikutnya"));
    expect(onSearch).toHaveBeenLastCalledWith({ cursor: "next" });
    expect(screen.getByRole("cell", { name: "1.200" })).toBeTruthy();
});

test("a closed sheet gives the focus back to the button that opened it (DS-A07)", async () => {
    const { user } = setup();
    const add = await button("Tambah Divisi");
    await user.click(add);
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText(/Nama Divisi/)));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(document.activeElement).toBe(add));
});

test("a reader sees no write action", async () => {
    setup(["division:read"]);
    await screen.findByRole("cell", { name: "Operasional" });
    expect(screen.queryByRole("button", { name: "Tambah Divisi" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Ubah" })).toBeNull();
});

test("a refused save keeps the input: field error, then form message (FF06)", async () => {
    const { user, refresh } = setup();
    server.createDivisionFn
        .mockRejectedValueOnce(failure({ status: 422, details: [{ path: "name", code: "taken", message: "x" }] }))
        .mockRejectedValueOnce(failure({ message: "Nama ini sudah dipakai." }));
    await user.click(await button("Tambah Divisi"));
    const name = await screen.findByLabelText(/Nama Divisi/);
    await user.type(name, "Umum");
    await user.click(await button("Simpan"));
    await screen.findByText("Nama divisi ini sudah dipakai. Gunakan nama lain.");
    expect(document.activeElement).toBe(name);
    await user.click(await button("Simpan"));
    expect((await screen.findByRole("alert")).textContent).toBe("Nama ini sudah dipakai.");
    expect((name as HTMLInputElement).value).toBe("Umum");
    expect(refresh).not.toHaveBeenCalled();
});

test("a newer version shows the banner and keeps the draft (FD11)", async () => {
    server.getDivisionFn.mockResolvedValue({ ...row, name: "Operasi", version: 2 });
    const { user } = setup();
    await user.click(await button("Ubah"));
    const name = await screen.findByLabelText<HTMLInputElement>(/Nama Divisi/);
    await user.type(name, " A");
    await screen.findByText(/Data ini sudah berubah/);
    expect(name.value).toBe("Operasional A");
    await user.click(await button("Muat Ulang"));
    await screen.findByText("Buang perubahan?");
    expect(name.value).toBe("Operasional A");
    await user.click(await button("Buang"));
    expect(name.value).toBe("Operasi");
});

test("a lost answer is uncertain, and the retry sends the same key (FS10, DS-M07)", async () => {
    const { user } = setup();
    server.deactivateDivisionFn.mockRejectedValueOnce(new TypeError("lost")).mockResolvedValueOnce(row);
    await user.click(await button("Nonaktifkan"));
    await user.type(await screen.findByLabelText(/Alasan/), "Digabung");
    await user.click(await button("Nonaktifkan"));
    await screen.findByText(/Status penyimpanan belum pasti/);
    await user.click(await button("Kirim Ulang"));
    const keys = server.deactivateDivisionFn.mock.calls.map(([options]) => options.data.idempotencyKey);
    expect(keys).toHaveLength(2);
    expect(keys[0]).toBe(keys[1]);
});
