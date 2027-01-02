import { company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { QueryClient } from "@tanstack/react-query";
import { isNotFound } from "@tanstack/react-router";
import { expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { getCompanyFn } from "./company.functions";
import { companyQueries } from "./company.queries";
import { loadCompany } from "./company.route";
import { companyForm, companySearch, deactivationReason, reasonForm, toQuery } from "./company.schema";

vi.mock("./company.functions");

const messages = (value: object) => companyForm.safeParse(value).error?.issues.map(({ message }) => message);
const valid = { code: "PTA", name: "PT A", address: "", phone: "", email: "" };

test("a bad value in the address falls back and never breaks the page (FD04)", () => {
    expect(companySearch.parse({ q: "x".repeat(65), status: "gone", page: 1.5, limit: 0, sort: "logo" })).toEqual({});
    expect(companySearch.parse({ q: " pta ", status: "inactive", page: 2, limit: 10, sort: "-code" })).toEqual({
        q: "pta",
        status: "inactive",
        page: 2,
        limit: 10,
        sort: "-code",
    });
    expect(companySearch.parse({ q: "  " })).toEqual({});
});

test("each message says how to fix its field", () => {
    expect(messages({ ...valid, code: " ", name: "" })).toEqual(["Kode wajib diisi.", "Nama wajib diisi."]);
    expect(messages({ ...valid, code: "x".repeat(21), name: "x".repeat(201) })).toEqual([
        "Kode maksimal 20 karakter.",
        "Nama maksimal 200 karakter.",
    ]);
    expect(messages({ ...valid, address: "x".repeat(501), phone: "1".repeat(31) })).toEqual([
        "Alamat maksimal 500 karakter.",
        "Telepon maksimal 30 karakter.",
    ]);
    expect(messages({ ...valid, email: "bukan email" })).toEqual(["Isi email seperti nama@perusahaan.co.id."]);
    expect(messages({ ...valid, email: `${"x".repeat(250)}@a.id` })?.[0]).toBe("Email maksimal 254 karakter.");
});

test("the contact is optional, and spaces around a value go away", () => {
    expect(companyForm.parse({ ...valid, code: " PTA ", email: " a@b.id " })).toEqual({ ...valid, email: "a@b.id" });
});

test("a status change needs a reason of the fixed list (BR5, S14)", () => {
    expect(reasonForm.safeParse({ reason: "" }).error?.issues[0]?.message).toBe("Pilih alasan.");
    expect(deactivationReason.safeParse("operations_resumed").success).toBe(false);
});

test("a key holds the context, then every value of its read (FA06)", () => {
    const list = companyQueries.list(group, toQuery({ q: "pt", page: 2 })).queryKey;
    expect(list).toEqual(["company", group, "list", { q: "pt", page: 2, limit: 20, sort: "name" }]);
    expect(companyQueries.detail(group, COMPANY).queryKey).not.toEqual(
        companyQueries.detail(company(COMPANY), COMPANY).queryKey,
    );
    expect(companyQueries.watch(group, COMPANY).queryKey).toEqual(["company", group, "watch", COMPANY]);
});

const refused = (status: number, code: string) =>
    new AppError({ status, code, message: "x", details: [], requestId: "" });
const load = (id: string) => loadCompany(new QueryClient(), group, id).catch((cause: unknown) => cause);

test("an unknown Company and an address that is no id are the not-found page (FD03)", async () => {
    const read = vi.mocked(getCompanyFn);
    read.mockRejectedValueOnce(refused(404, "not_found"));
    expect(isNotFound(await load(OTHER_COMPANY))).toBe(true);
    expect(isNotFound(await load("not-an-id"))).toBe(true);
    expect(read).toHaveBeenCalledOnce();
    read.mockRejectedValueOnce(refused(403, "permission_denied"));
    expect(await load(OTHER_COMPANY)).toMatchObject({ status: 403 });
});
