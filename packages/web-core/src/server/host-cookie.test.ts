import { expect, test } from "vitest";
import { hostCookie } from "./host-cookie";

const cookie = hostCookie("__Host-test-session");
const attributes = { httpOnly: true, secure: true, sameSite: "lax", path: "/" };

test("a __Host- cookie is HttpOnly, Secure, Lax, on /, and has no domain (FS02)", () => {
    const end = new Date("2027-01-01T00:00:00Z");
    expect(cookie.name).toBe("__Host-test-session");
    expect(cookie.options({ expires: end })).toEqual({ ...attributes, expires: end });
    expect(cookie.options({ maxAge: 600 })).toEqual({ ...attributes, maxAge: 600 });
    expect(cookie.options()).toEqual(attributes);
    expect(cookie.options()).not.toHaveProperty("domain");
});

test("a removal keeps the attributes, or a browser refuses the Set-Cookie of a __Host- name", () => {
    expect(cookie.options({ maxAge: 0 })).toEqual({ ...attributes, maxAge: 0 });
});
