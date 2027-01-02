import { group } from "@hris/web-core/active-context";
import { expect, test } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { accountQueries } from "./account.queries";
import { changedFields, newGroupPersonForm, peopleSearch, personForm, toQuery, toReport } from "./account.schema";
import { HR_STAFF } from "./fake-people";

test("the URL holds no search text, and a bad value falls back (FD04, FS11)", () => {
    expect(
        peopleSearch.parse({ q: "Budi", access: "active", company: COMPANY, page: 2, limit: 50, sort: "-name" }),
    ).toEqual({
        access: "active",
        company: COMPANY,
        page: 2,
        limit: 50,
        sort: "-name",
    });
    expect(peopleSearch.parse({ access: "gone", company: "x", page: 1001, limit: 101, sort: "email" })).toEqual({});
    expect(peopleSearch.parse({ page: 0, limit: 0, sort: 1 })).toEqual({});
});

test("the query fills the first page, 20 rows, and the order by name (ADR 0028)", () => {
    expect(toQuery({})).toEqual({ page: 1, limit: 20, sort: "name" });
    expect(toQuery({ page: 3, limit: 50, sort: "-username" }, "bud")).toEqual({
        q: "bud",
        page: 3,
        limit: 50,
        sort: "-username",
    });
});

test("a report takes the filter and the sort of the list, without its page (AC13)", () => {
    const query = toQuery({ page: 3, limit: 50, sort: "-name", access: "active", company: COMPANY }, "bud");
    expect(toReport(query, [], ["name"])).toEqual({
        q: "bud",
        access: "active",
        company_id: COMPANY,
        sort: "-name",
        columns: ["name"],
    });
    expect(toReport(query, [COMPANY], ["name"]).ids).toEqual([COMPANY]);
});

test("each value of a list is in its key, and the context comes second (FA06)", () => {
    const search = { q: "bud", access: "active", company_id: COMPANY, page: 2, limit: 20, sort: "name" } as const;
    const { queryKey } = accountQueries.list(group, search);
    expect(queryKey).toEqual(["account", group, "list", search]);
    expect(accountQueries.roleOptions(group, COMPANY, "st").queryKey).not.toEqual(
        accountQueries.roleOptions(group, OTHER_COMPANY, "st").queryKey,
    );
});

const messages = (value: unknown, schema: typeof personForm | typeof newGroupPersonForm) =>
    (schema.safeParse(value).error?.issues ?? []).map(({ path, message }) => [path.join("."), message]);

test("the messages of the name and the email say how to fix them (DS-O04)", () => {
    expect(messages({ name: " ", email: "" }, personForm)).toEqual([["name", "Nama wajib diisi."]]);
    expect(messages({ name: "x".repeat(201), email: "bukan" }, personForm)).toEqual([
        ["name", "Nama maksimal 200 karakter."],
        ["email", "Isi email seperti nama@perusahaan.co.id."],
    ]);
});

const line = { company_id: COMPANY, company_name: "PT Contoh Satu", role_id: HR_STAFF };
const blank = { name: "", email: "", roles: [], group_role_id: "", reason: "first_setup" };

test("AC16: a new person of the Group needs a Jabatan or a Group role, also while the name is open", () => {
    const text = "Pilih minimal satu Perusahaan, atau satu Role Grup.";
    expect(messages(blank, newGroupPersonForm)).toEqual([
        ["name", "Nama wajib diisi."],
        ["roles", text],
    ]);
    const named = { ...blank, name: "Budi" };
    expect(messages({ ...named, roles: [line] }, newGroupPersonForm)).toEqual([]);
    expect(messages({ ...named, group_role_id: HR_STAFF }, newGroupPersonForm)).toEqual([]);
    expect(messages({ ...named, roles: [{ ...line, role_id: "" }] }, newGroupPersonForm)).toEqual([
        ["roles.0.role_id", "Pilih jabatan."],
    ]);
});

test("a change sends only what changed, and never the name of an Employee (FD11)", () => {
    const base = { name: "Budi", email: "budi@contoh.test", name_from_employee: false, version: 5 };
    expect(changedFields(base, { name: "Budi S", email: "budi@contoh.test" })).toEqual({ name: "Budi S", version: 5 });
    expect(changedFields(base, { name: "Budi", email: "" })).toEqual({ email: "", version: 5 });
    expect(changedFields({ ...base, email: null }, { name: "Budi", email: "" })).toEqual({ version: 5 });
    expect(changedFields({ ...base, name_from_employee: true }, { name: "X", email: "a@contoh.test" })).toEqual({
        email: "a@contoh.test",
        version: 5,
    });
});
