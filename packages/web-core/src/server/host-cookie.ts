/** A `__Host-` cookie needs Secure, path "/", and no domain (FS02). A browser refuses any other form, also a removal. */
const ATTRIBUTES = { httpOnly: true, secure: true, sameSite: "lax", path: "/" } as const;

/** The app names the cookie and sets it with its own `setCookie`. `maxAge: 0` removes it. */
export function hostCookie(name: `__Host-${string}`) {
    return {
        name,
        options: (end?: { expires?: Date; maxAge?: number }) => ({ ...ATTRIBUTES, ...end }),
    };
}
