/** The calls of the sign-in. Every token stays on this side: in a cookie or toward the API (FS02, AB18). */
import { AppError } from "@hris/web-core/app-error";
import { deviceLabel } from "@hris/web-core/device-label";
import { appError, log, unwrap } from "@hris/web-core/server";
import { getRequestHeader } from "@tanstack/react-start/server";
import {
    apiFor,
    clearChallenge,
    clearSession,
    readActor,
    readChallenge,
    readDevice,
    readToken,
    writeChallenge,
    writeDevice,
    writeSession,
} from "#/server/session";
import type { CodeRequest, SignInValues } from "./sign-in.schema";

/** An older session of this browser ends at the API first, so none stays behind (AB16). */
export async function startSession(requestId: string, token: string, expiresAt: string | null) {
    if (readToken()) {
        try {
            unwrap(await apiFor(requestId).POST("/auth/sign-out"));
        } catch (cause) {
            // The sign-in goes on: the old session ends by itself, and the new one replaces its cookie.
            log("warn", "the older session did not end", { requestId, cause: (cause as Error).name });
        }
    }
    writeSession(token, expiresAt);
    clearChallenge();
}

export async function signIn(requestId: string, values: SignInValues) {
    const body = { ...values, device_token: readDevice() };
    const step = unwrap(await apiFor(requestId).POST("/auth/hr/sign-in", { body }));
    if (step.next === "session" && step.token) {
        await startSession(requestId, step.token, step.expires_at ?? null);
    } else if (step.next !== "session" && step.challenge) {
        // The password was just typed, so the next step does not ask for it again.
        writeChallenge({ challenge: step.challenge, next: step.next, needs_password: false });
    } else {
        throw appError(500, "internal", requestId);
    }
    return { next: step.next };
}

export async function finishWithCode(requestId: string, { way, ...values }: CodeRequest) {
    const started = readChallenge();
    if (!started) return { next: "restart" as const };
    const trusts = way === "totp" && "trust_device" in values && values.trust_device;
    const body = {
        ...values,
        challenge: started.challenge,
        device_token: readDevice(),
        device_label: trusts ? deviceLabel(getRequestHeader("user-agent")) : undefined,
    };
    const done = unwrap(await apiFor(requestId).POST("/auth/hr/sign-in/code", { body }));
    await startSession(requestId, done.token, done.expires_at);
    if (done.device_token) writeDevice(done.device_token);
    return { next: "session" as const };
}

/** What the code page may know about the started sign-in (plan N3). */
export function signInState() {
    const started = readChallenge();
    if (!started) return null;
    const { next, needs_password } = started;
    return { next, needs_password, has_device: Boolean(readDevice()) };
}

/** Whether this browser is signed in. The API says so; a dead cookie goes away here (AC35, AC42). */
export async function hasLiveSession(requestId: string) {
    if (!readToken()) return false;
    try {
        await readActor(requestId);
        return true;
    } catch (cause) {
        if (!(cause instanceof AppError) || cause.status !== 401) throw cause;
        clearSession();
        return false;
    }
}
