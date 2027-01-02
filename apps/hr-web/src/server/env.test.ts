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
    expect(env).toMatchObject({ APP_NAME: "HRIS", APP_ENV: "production" });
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
    ["FILE_STORAGE_ORIGIN", "http://files.example.test/bucket/"], // no encryption on the way to another machine
    ["FILE_STORAGE_ORIGIN", "https://files.example.test"], // the buckets of strangers can share the origin
    ["FILE_STORAGE_ORIGIN", "https://files.example.test/"],
    ["FILE_STORAGE_ORIGIN", "https://files.example.test/bucket"], // without the last slash the policy allows no file in it
    ["FILE_STORAGE_ORIGIN", "https://files.example.test/bucket/logos/"], // one bucket, nothing below it
    ["FILE_STORAGE_ORIGIN", "https://files.example.test/../"],
    ["FILE_STORAGE_ORIGIN", "https://*.example.test/bucket/"], // one origin, nothing wider
    ["FILE_STORAGE_ORIGIN", "https://a.test/bucket/;script-src"],
    ["FILE_STORAGE_ORIGIN", "https:"],
    ["MAP_STYLE_URL", "http://tiles.example.test/style"], // no encryption on the way to another machine
    ["MAP_STYLE_URL", "https://*.example.test/style"], // it goes into the policy: one host, no wildcard
    ["MAP_STYLE_URL", "https://a.test;script-src/style"],
    ["MAP_STYLE_URL", "https://user:secret@tiles.example.test/style"], // the browser gets this address
    ["MAP_STYLE_URL", "javascript:alert(1)"],
    ["MAP_STYLE_URL", "/styles/liberty"],
])("a bad %s stops the server code (FS13)", async (name, value) => {
    process.env[name] = value;
    await expect(load()).rejects.toThrow(name);
});

test("the storage is optional; https works everywhere, http on this machine only (ADR 0024)", async () => {
    process.env.FILE_STORAGE_ORIGIN = "";
    expect((await load()).FILE_STORAGE_ORIGIN).toBeUndefined();
    for (const origin of [
        "https://files.example.test/bucket/",
        "http://127.0.0.1:9000/hris-core-dev/",
        "http://localhost:9000/hris-core-dev/",
    ]) {
        vi.resetModules();
        process.env.FILE_STORAGE_ORIGIN = origin;
        expect((await load()).FILE_STORAGE_ORIGIN).toBe(origin);
    }
});

test("the map is optional; https works everywhere, http on this machine only (ADR 0029)", async () => {
    process.env.MAP_STYLE_URL = "";
    expect((await load()).MAP_STYLE_URL).toBeUndefined();
    for (const style of [
        "https://tiles.example.test/styles/liberty",
        "http://127.0.0.1:8080/style.json",
        "http://localhost:8080/style.json",
    ]) {
        vi.resetModules();
        process.env.MAP_STYLE_URL = style;
        expect((await load()).MAP_STYLE_URL).toBe(style);
    }
});
