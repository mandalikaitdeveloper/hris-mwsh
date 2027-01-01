import { company, group } from "@hris/web-core/active-context";
import { expect, test } from "vitest";
import { entriesOf } from "#/components/layout/navigation";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { STRUCTURE } from "./fake-api";
import { organizationQueries, structureKeys } from "./organization.queries";
import { companySearch, divisionForm, nameForm, roleForm } from "./organization.schema";
import { buildTree, type DivisionNode, filterTree } from "./organization.tree";

const names = (nodes: DivisionNode[]): unknown[] =>
    nodes.map(({ division, roles, children }) => [
        division.name,
        roles.map(({ position_name }) => position_name),
        ...names(children),
    ]);
const tree = buildTree(STRUCTURE);

test("the flat answer becomes a tree with its Jabatan, in the order of the API", () => {
    expect(names(tree)).toEqual([["Direksi", ["Direktur"], ["HR", ["Manager"]]]]);
});

test("a match keeps the Divisions above it, without a difference of capitals", () => {
    expect(names(filterTree(tree, " manag "))).toEqual([["Direksi", [], ["HR", ["Manager"]]]]);
});

test("a matching Division keeps everything below it", () => {
    expect(names(filterTree(tree, "direksi"))).toEqual([["Direksi", ["Direktur"], ["HR", ["Manager"]]]]);
});

test("the full name of a Jabatan matches too; no text keeps the tree; no match is empty", () => {
    expect(names(filterTree(tree, "hr · man"))).toEqual([["Direksi", [], ["HR", ["Manager"]]]]);
    expect(filterTree(tree, "  ")).toBe(tree);
    expect(filterTree(tree, "gudang")).toEqual([]);
});

test("a bad Company in the address falls back (FD04)", () => {
    expect(companySearch.parse({ company: "x" })).toEqual({ company: undefined });
    expect(companySearch.parse({ company: COMPANY })).toEqual({ company: COMPANY });
});

test("the messages of the fields are the ones of the copy table (DS-W10)", () => {
    const messages = (result: { error?: { issues: { message: string }[] } }) =>
        result.error?.issues.map(({ message }) => message);
    expect(messages(nameForm.safeParse({ name: "  " }))).toEqual(["Nama wajib diisi."]);
    expect(messages(divisionForm.safeParse({ name: "x".repeat(101), parent_id: "" }))).toEqual([
        "Nama maksimal 100 karakter.",
    ]);
    expect(messages(roleForm.safeParse({ division_id: "", position_id: "" }))).toEqual([
        "Pilih divisi.",
        "Pilih posisi.",
    ]);
});

test("a key holds the active context and the Company (FA06)", () => {
    const key = (mode: "company" | "group", companyId = COMPANY) =>
        organizationQueries.structure({ mode, companyId }).queryKey;
    expect(key("company")).toEqual(["organization", company(COMPANY), "structure", COMPANY]);
    expect(key("group")).toEqual(["organization", group, "structure", COMPANY]);
    expect(key("group", OTHER_COMPANY)).not.toEqual(key("group"));
});

test("a change of a structure reaches both modes of that Company, and no other one (FD10)", () => {
    expect(structureKeys(COMPANY)).toEqual([
        ["organization", group, "structure", COMPANY],
        ["organization", company(COMPANY), "structure", COMPANY],
    ]);
});

test("the menu of each mode holds the structure as one screen, and only with its right (FS12, DS-HR04)", () => {
    const entries = (context: typeof group, permissions: string[]) =>
        entriesOf(context, { permissions, references: [] }).map(({ screen, label, to }) => [screen, label, to]);
    expect(entries(group, ["organization_setup:read"])).toEqual([
        ["organization", "Struktur Organisasi", "/group/organization"],
    ]);
    expect(entries(company(COMPANY), ["organization:read"])).toEqual([
        ["organization", "Struktur Organisasi", "/c/$companyId/organization"],
    ]);
    // One entry with either right: each part of the page shows by itself (L14).
    expect(entries(group, ["group_role:read"])).toEqual([
        ["organization", "Struktur Organisasi", "/group/organization"],
    ]);
    expect(entries(group, [])).toEqual([]);
});
