import { expect, test } from "vitest";
import { can } from "./rights";

const none = { permissions: [], references: [] };

test("a public or session operation needs no key, a keyed one needs its key (FS12)", () => {
    expect(can(none, "POST /auth/sign-out")).toBe(true);
    expect(can(none, "GET /hr/session")).toBe(true);
    expect(can(none, "GET /hr/accounts/{id}/access")).toBe(false);
    expect(can({ ...none, permissions: ["account:access"] }, "GET /hr/accounts/{id}/access")).toBe(true);
});
