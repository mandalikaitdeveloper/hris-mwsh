/** The setup of the second factor. The challenge and the session token stay on this side (FS02, AB18). */
import { unwrap } from "@hris/web-core/server";
import { apiFor, readChallenge } from "#/server/session";
import type { ConfirmRequest } from "./second-factor.schema";
import { startSession } from "./sign-in.server";

const startedSetup = () => {
    const started = readChallenge();
    return started?.next === "setup" ? started : undefined;
};

/** Each call makes a new secret at the API, so the page asks once. */
export async function setUpFactor(requestId: string) {
    const started = startedSetup();
    if (!started) return { next: "restart" as const };
    const body = { challenge: started.challenge };
    const { secret, otpauth_url } = unwrap(await apiFor(requestId).POST("/auth/hr/sign-in/setup", { body }));
    return { next: "scan" as const, secret, otpauth_url };
}

export async function confirmFactor(requestId: string, values: ConfirmRequest) {
    const started = startedSetup();
    if (!started) return { next: "restart" as const };
    const body = { ...values, challenge: started.challenge };
    const done = unwrap(await apiFor(requestId).POST("/auth/hr/sign-in/setup/confirm", { body }));
    await startSession(requestId, done.token, done.expires_at);
    return { next: "codes" as const, recovery_codes: done.recovery_codes };
}
