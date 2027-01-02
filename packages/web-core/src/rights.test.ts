import type { Operation } from "@hris/api-client";
import { expect, test, vi } from "vitest";
import { can } from "./rights";

// No operation of the contract has several keys yet, so the map gets one.
vi.mock("@hris/api-client", async (original) => {
    const { operations } = await original<typeof import("@hris/api-client")>();
    return { operations: { ...operations, "PUT /hr/days": { permission: ["day:write", "day:write_own"] } } };
});
const twoKeys = "PUT /hr/days" as Operation; // reason: only the map above knows it

const none = { permissions: [], references: [] };

test("a public or session operation needs no key, a keyed one needs its key (FS12)", () => {
    expect(can(none, "POST /auth/sign-out")).toBe(true);
    expect(can(none, "GET /hr/session")).toBe(true);
    expect(can(none, "GET /hr/accounts/{id}/access")).toBe(false);
    expect(can({ ...none, permissions: ["account:access"] }, "GET /hr/accounts/{id}/access")).toBe(true);
});

test("an operation with several keys needs one of them (S01, FS12)", () => {
    expect(can({ ...none, permissions: ["day:write"] }, twoKeys)).toBe(true);
    expect(can({ ...none, permissions: ["account:access", "day:write_own"] }, twoKeys)).toBe(true);
    expect(can({ ...none, permissions: ["day:write", "day:write_own"] }, twoKeys)).toBe(true);
    expect(can(none, twoKeys)).toBe(false);
    expect(can({ permissions: ["day:read", "day"], references: ["day:write"] }, twoKeys)).toBe(false);
});
