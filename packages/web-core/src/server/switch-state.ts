import "@tanstack/react-start/server-only";
import { randomBytes, timingSafeEqual } from "node:crypto";

/** The random value that proves that this app started the change (ADR 0023). */
export const makeSwitchState = () => randomBytes(32).toString("base64url");

/** In constant time, so the time of the answer tells nothing about the state of the cookie (AB15). */
export function sameSwitchState(expected: string | undefined, actual: string | undefined) {
    if (!expected || !actual) return false;
    const a = Buffer.from(expected);
    const b = Buffer.from(actual);
    return a.length === b.length && timingSafeEqual(a, b);
}
