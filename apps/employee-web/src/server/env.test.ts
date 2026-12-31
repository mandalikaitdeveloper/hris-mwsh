import { afterEach, beforeEach, expect, test, vi } from "vitest";

const saved = { ...process.env };
const load = async () => (await import("./env")).env;

beforeEach(() => vi.resetModules());
afterEach(() => {
    process.env = { ...saved };
});

test("APP_NAME and APP_ENV have defaults, APP_ICON_DIR is optional (FS13)", async () => {
    delete process.env.APP_NAME;
    delete process.env.APP_ENV;
    process.env.APP_ICON_DIR = ""; // an empty line in .env means "not set"
    const env = await load();
    expect(env).toMatchObject({ APP_NAME: "HRIS Karyawan", APP_ENV: "production" });
    expect(env.APP_ICON_DIR).toBeUndefined();
});

test.each(["API_URL", "WEB_SERVER_SECRET", "HR_APP_URL", "EMPLOYEE_APP_URL"])(
    "a missing %s stops the server code with its name (FS13)",
    async (name) => {
        process.env[name] = ""; // an empty value counts as missing
        await expect(load()).rejects.toThrow(name);
    },
);

test.each([
    ["WEB_SERVER_SECRET", "too-short"], // the API needs 32 characters
    ["HR_APP_URL", "javascript:alert(1)"],
    ["PORT", "abc"],
])("a bad %s stops the server code (FS13)", async (name, value) => {
    process.env[name] = value;
    await expect(load()).rejects.toThrow(name);
});
