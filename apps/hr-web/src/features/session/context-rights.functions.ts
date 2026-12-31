import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";

/** The rights of the person in one active context, for what the page shows. The API checks each call again (FS01). */
export const contextRightsFn = createServerFn()
    .middleware([operation("GET /hr/session")])
    .handler(({ context: { actor } }) => ({
        permissions: [...actor.permissions],
        references: [...actor.references],
    }));
