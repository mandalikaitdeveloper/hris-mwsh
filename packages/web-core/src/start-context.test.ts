import { expect, test } from "vitest";
import { startContext } from "./start-context";

const a = { id: "a", name: "PT Contoh A" };
const b = { id: "b", name: "PT Contoh B" };
const rina = { companies: [b, a], group_keys: [] };

test("AC47: the last Company of this browser opens", () => {
    expect(startContext({ ...rina, last: "b" })).toEqual({ kind: "company", companyId: "b" });
});

test("AC47: another browser has no last one, so the first by name opens", () => {
    expect(startContext(rina)).toEqual({ kind: "company", companyId: "a" });
});

test("AC48: a last Company that the Account may no longer use is ignored", () => {
    expect(startContext({ companies: [a], group_keys: [], last: "b" })).toEqual({ kind: "company", companyId: "a" });
});

test("AC48: the names sort with the Indonesian locale, not by code point", () => {
    const companies = [
        { id: "z", name: "PT Zeta" },
        { id: "e", name: "pt alfa" },
    ];
    expect(startContext({ companies, group_keys: [] })).toEqual({ kind: "company", companyId: "e" });
});

test("AC47: the Group mode returns when it was the last choice and the Account has a Group role", () => {
    const input = { companies: [a], group_keys: ["account_setup:access"], last: "group" };
    expect(startContext(input)).toEqual({ kind: "group" });
    expect(startContext({ ...input, group_keys: [] })).toEqual({ kind: "company", companyId: "a" });
});

test("AC48: a Group role only opens the Group mode", () => {
    expect(startContext({ companies: [], group_keys: ["account_setup:access"], last: "a" })).toEqual({ kind: "group" });
});

test("AC48: an Account without any role has no access", () => {
    expect(startContext({ companies: [], group_keys: [], last: "a" })).toBeNull();
});
