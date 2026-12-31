import { expect, test } from "vitest";
import { safeRedirect } from "./safe-redirect";

// AB13: a link must not send the person to another site after the sign-in.
test.each([
    ["/c/1/divisions?status=active", "/c/1/divisions?status=active"],
    ["https://evil.test", "/"],
    ["//evil.test", "/"],
    ["/\\evil.test", "/"],
    ["//[", "/"],
    ["/.//evil.test", "/"],
    ["/%2e//evil.test", "/"],
    ["javascript:alert(1)", "/"],
    [undefined, "/"],
])("AB13: redirect target %s goes to %s (FS04)", (target, expected) => {
    expect(safeRedirect(target)).toBe(expected);
});
