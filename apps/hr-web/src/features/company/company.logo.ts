/** The steps of a logo in the browser: start, transfer, completion (`docs/modules/company/flow.md` → Logo). */
import type { ActiveContext } from "@hris/web-core/active-context";
import { AppError, errorText, isUncertain } from "@hris/web-core/app-error";
import {
    completeLogoFn,
    completeOwnLogoFn,
    removeLogoFn,
    removeOwnLogoFn,
    startLogoFn,
    startOwnLogoFn,
} from "./company.functions";
import { LOGO_ERRORS, LOGO_PROBLEMS } from "./company.labels";
import { logoKind } from "./company.schema";
import type { CompanyRecord } from "./company.server";
import { sendLogo } from "./logo-transfer";

/** The limit of the contract. It only helps the person before a transfer: the API checks the size and the bytes (BR8). */
const MAX_BYTES = 2 * 1024 * 1024;

/** A step that ended without an answer of the API that explains it. */
class LogoError extends Error {
    readonly problem: keyof typeof LOGO_PROBLEMS;
    constructor(problem: keyof typeof LOGO_PROBLEMS) {
        super(`logo: ${problem}`);
        this.problem = problem;
    }
}

/** The storage speaks https. Only this machine may do without (ADR 0024). Anything else gets no file and no image (FS03). */
export function isStorageAddress(address: string) {
    if (!URL.canParse(address)) return false;
    const { protocol, hostname } = new URL(address);
    return protocol === "https:" || (protocol === "http:" && ["127.0.0.1", "[::1]", "localhost"].includes(hostname));
}

/** The operations of each mode. The own profile names no Company: the context does (S09). */
const operationsOf = (context: ActiveContext, id: string) =>
    context.kind === "group"
        ? {
              start: (body: Parameters<typeof startLogoFn>[0]["data"]["body"]) =>
                  startLogoFn({ data: { context, id, body } }),
              complete: (upload_id: string) => completeLogoFn({ data: { context, id, upload_id } }),
              remove: () => removeLogoFn({ data: { context, id } }),
          }
        : {
              start: (body: Parameters<typeof startLogoFn>[0]["data"]["body"]) =>
                  startOwnLogoFn({ data: { context, body } }),
              complete: (upload_id: string) => completeOwnLogoFn({ data: { context, upload_id } }),
              remove: () => removeOwnLogoFn({ data: { context } }),
          };

export const removeLogo = (context: ActiveContext, id: string) => operationsOf(context, id).remove();

/** Each call starts a new transfer. The signed address never leaves it, so no cache holds it. */
export async function uploadLogo(context: ActiveContext, id: string, file: File): Promise<CompanyRecord> {
    const kind = logoKind.safeParse(file.type);
    if (!kind.success || file.size === 0) throw new LogoError("refused");
    if (file.size > MAX_BYTES) throw new LogoError("tooLarge");
    const { start, complete } = operationsOf(context, id);
    const upload = await start({ content_type: kind.data, size: file.size });
    // The cause of a failed transfer can hold the signed address, so it stops here.
    const sent = isStorageAddress(upload.url) && (await sendLogo(file, upload).catch(() => false));
    if (!sent) throw new LogoError("failed");
    return complete(upload.id).catch((cause: unknown) => {
        // The upload ended meanwhile. A Company that is gone says so at the next start.
        if (cause instanceof AppError && cause.status === 404) throw new LogoError("failed");
        // The logo may be saved: no answer arrived (DS-M07).
        throw isUncertain(cause) ? new LogoError("uncertain") : cause;
    });
}

/** What the page says, and whether the same file is worth another start (BR9). */
export function logoProblem(cause: unknown): { text: string; again: boolean } {
    if (cause instanceof LogoError)
        return {
            text: LOGO_PROBLEMS[cause.problem],
            again: cause.problem === "failed" || cause.problem === "uncertain",
        };
    // Only the start is left: nothing changed yet.
    if (isUncertain(cause)) return { text: LOGO_PROBLEMS.failed, again: true };
    return { text: errorText(cause, LOGO_ERRORS), again: false };
}
