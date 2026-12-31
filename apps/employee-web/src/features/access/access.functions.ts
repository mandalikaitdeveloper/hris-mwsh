import { requestScope } from "@hris/web-core/request-scope";
import { createServerFn } from "@tanstack/react-start";
import { redeemRequest } from "./access.schema";
import { appLinks, redeem } from "./access.server";

// public: a person without a password has no session. The token of the link is the proof.
export const redeemFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(redeemRequest)
    .handler(({ data, context }) => redeem(context.requestId, data));

// public: two addresses of the deployment, no data.
export const appLinksFn = createServerFn()
    .middleware([requestScope])
    .handler(() => appLinks());
