import { requestScope } from "@hris/web-core/request-scope";
import { unwrap } from "@hris/web-core/server";
import { createServerFn } from "@tanstack/react-start";
import { sessionOnly } from "#/server/operation";
import { confirmRequest, newCodesRequest } from "./second-factor.schema";
import { confirmFactor, setUpFactor } from "./second-factor.server";

// public: it runs before a session exists. The challenge comes from its cookie.
export const setUpFactorFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .handler(({ context }) => setUpFactor(context.requestId));

// public: it runs before a session exists. It returns the recovery codes and no token.
export const confirmFactorFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(confirmRequest)
    .handler(({ data, context }) => confirmFactor(context.requestId, data));

export const newRecoveryCodesFn = createServerFn({ method: "POST" })
    .middleware([sessionOnly])
    .validator(newCodesRequest)
    .handler(async ({ data, context }) => {
        const { recovery_codes } = unwrap(await context.api.POST("/hr/account/recovery-codes", { body: data }));
        return { recovery_codes };
    });
