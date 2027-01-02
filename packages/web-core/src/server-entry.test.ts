import { expect, test } from "vitest";
import shared, { serverOptions } from "./server-entry";

test("the shared server entry keeps 64 KB, and an app can take another limit (S06)", () => {
    expect(shared).toEqual({ maxRequestBodySize: 64 * 1024 });
    expect(serverOptions(2 * 1024 * 1024)).toEqual({ maxRequestBodySize: 2 * 1024 * 1024 });
});
