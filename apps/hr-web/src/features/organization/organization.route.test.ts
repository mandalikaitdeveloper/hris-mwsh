import { AppError } from "@hris/web-core/app-error";
import { QueryClient, queryOptions } from "@tanstack/react-query";
import { isNotFound } from "@tanstack/react-router";
import { expect, test, vi } from "vitest";
import { session } from "../../../test/frame";
import { JABATAN } from "./fake-api";
import * as functions from "./organization.functions";
import { loadCompanies, loadRecord } from "./organization.route";

vi.mock("./organization.functions");

const refused = (status: number) =>
    new AppError({ status, code: "not_found", message: "Pesan", details: [], requestId: "" });
const load = (id: string, read: () => Promise<string>) =>
    loadRecord(new QueryClient(), id, queryOptions({ queryKey: ["one", id], queryFn: read, retry: false }));

test("the page waits for its record", async () => {
    const read = vi.fn(async () => "record");
    await load(JABATAN, read);
    expect(read).toHaveBeenCalledOnce();
});

test("an unknown record, and an id that is none, are the not-found page (FD03)", async () => {
    const read = vi.fn(() => Promise.reject(refused(404)));
    await expect(load(JABATAN, read)).rejects.toSatisfy(isNotFound);
    read.mockClear();
    await expect(load("not-an-id", read)).rejects.toSatisfy(isNotFound);
    expect(read).not.toHaveBeenCalled();
});

test("another failure reaches the error page", async () => {
    await expect(load(JABATAN, () => Promise.reject(refused(503)))).rejects.toMatchObject({ status: 503 });
});

test("the loader of the structure asks for the Companies only with the right for the structure (L14)", async () => {
    const asked = vi.mocked(functions.companyOptionsFn).mockResolvedValue([]);
    await loadCompanies(new QueryClient(), session({ group_keys: ["group_role:read"] }));
    expect(asked).not.toHaveBeenCalled();
    await loadCompanies(new QueryClient(), session({ group_keys: ["organization_setup:read"] }));
    expect(asked).toHaveBeenCalledOnce();
});
