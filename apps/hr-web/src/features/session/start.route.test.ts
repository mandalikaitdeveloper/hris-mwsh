import { company, group } from "@hris/web-core/active-context";
import { isRedirect } from "@tanstack/react-router";
import { expect, test, vi } from "vitest";
import { COMPANY } from "../../../test/mock-api";
import { signedInGuard, startRedirect } from "./start.route";

const target = (result: Parameters<typeof startRedirect>[0]) => {
    const redirect = startRedirect(result);
    expect(isRedirect(redirect)).toBe(true);
    return redirect.options;
};

test("`/` goes to the chosen context (BR34)", () => {
    expect(target({ signedIn: true, context: company(COMPANY) })).toMatchObject({
        to: "/c/$companyId",
        params: { companyId: COMPANY },
    });
    expect(target({ signedIn: true, context: group })).toMatchObject({ to: "/group" });
    expect(target({ signedIn: true, context: null })).toMatchObject({ to: "/no-access" });
    expect(target({ signedIn: false })).toMatchObject({ href: "/login" });
});

/** The guard of the layout with a cache that had `before` and gets `answer` from the server. */
async function guard(before: object | undefined, answer: object | null) {
    const end = vi.fn();
    const queryClient = { getQueryData: () => before, query: async () => answer };
    const context = { queryClient, pageSession: { end } };
    // reason: the guard uses two methods of each
    const outcome = await signedInGuard(context as never, "/c/1?tab=2").catch((thrown: unknown) => thrown);
    return { outcome, end };
}

test("the guard of the layout lets a session through", async () => {
    const session = { name: "Sari Wulandari" };
    expect((await guard(undefined, session)).outcome).toBe(session);
});

test("a page that opens without a session goes to the sign-in page, without a reason (AC35)", async () => {
    const { outcome, end } = await guard(undefined, null);
    expect(isRedirect(outcome) && outcome.options).toMatchObject({ href: "/login?redirect=%2Fc%2F1%3Ftab%3D2" });
    expect(end).not.toHaveBeenCalled();
});

test("a click after the session ended takes the one path of the end (AC33, BR25)", async () => {
    const { outcome, end } = await guard({ name: "Sari Wulandari" }, null);
    expect(end).toHaveBeenCalledExactlyOnceWith("ended");
    expect(isRedirect(outcome)).toBe(true);
});
