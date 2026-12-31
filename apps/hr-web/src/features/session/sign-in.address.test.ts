import { expect, test } from "vitest";
import { nextAddress } from "./sign-in.address";

test.each([
    ["session", "/c/1?tab=a", "/c/1?tab=a"],
    ["session", "https://evil.test", "/"],
    ["session", undefined, "/"],
    ["code", undefined, "/login/code"],
    ["code", "/c/1", "/login/code?redirect=%2Fc%2F1"],
    ["setup", "/c/1", "/login/setup?redirect=%2Fc%2F1"],
    ["setup", "//evil.test", "/login/setup"],
] as const)("after next %s the target %s gives %s (FS04)", (next, target, address) => {
    expect(nextAddress(next, target)).toBe(address);
});
