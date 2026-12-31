import { redirect } from "@tanstack/react-router";
import type { PageSession } from "#/components/layout/page-session";
import type { QueryClient } from "@tanstack/react-query";
import { currentSessionQueries } from "./current-session.queries";
import type { startFn } from "./start.functions";

/** Where `/` leads (BR34). `href` keeps this file free of the search schema of the sign-in page. */
export function startRedirect(result: Awaited<ReturnType<typeof startFn>>) {
    if (!result.signedIn) return redirect({ href: "/login" });
    const { context } = result;
    if (!context) return redirect({ to: "/no-access" });
    if (context.kind === "group") return redirect({ to: "/group" });
    return redirect({ to: "/c/$companyId", params: { companyId: context.companyId } });
}

type Guard = { queryClient: QueryClient; pageSession: PageSession };

/** `beforeLoad` of the signed-in layout. UX only: each server function checks again (FS01). */
export async function signedInGuard({ queryClient, pageSession }: Guard, href: string) {
    const options = currentSessionQueries.current();
    const had = queryClient.getQueryData(options.queryKey);
    const session = await queryClient.query(options);
    if (session) return session;
    // This tab was signed in: a click found the end. It takes the path of every end, with its reason (AC33, BR25).
    if (had) pageSession.end("ended");
    throw redirect({ href: `/login?${new URLSearchParams({ redirect: href })}` });
}
