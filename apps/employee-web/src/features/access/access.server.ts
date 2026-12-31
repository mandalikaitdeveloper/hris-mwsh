import { unwrap } from "@hris/web-core/server";
import { env } from "#/server/env";
import { apiFor } from "#/server/session";
import type { RedeemRequest } from "./access.schema";

/** Sets the password. The API gives no session, so this writes no cookie (AC44). */
export async function redeem(requestId: string, body: RedeemRequest) {
    unwrap(await apiFor(requestId).POST("/auth/links/redeem", { body }));
}

/** The sign-in page of each app. The other address comes from the environment, never from the request (ADR 0023). */
export const appLinks = () => ({ employee: "/login", hr: new URL("/login", env.HR_APP_URL).href });
