import { createFileRoute, getRouteApi, redirect, useRouter } from "@tanstack/react-router";
import { SetupFlow } from "#/features/session/components/setup-flow";
import { FACTOR_TEXT } from "#/features/session/second-factor.labels";
import { nextAddress } from "#/features/session/sign-in.address";
import { signInStateFn } from "#/features/session/sign-in.functions";
import { codeSearch } from "#/features/session/sign-in.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(auth)/login/setup")({
    validateSearch: codeSearch,
    // UX only: the API checks the challenge itself. The confirm removes it, so nothing may run this again while
    // the codes show.
    beforeLoad: async ({ search }) => {
        const started = await signInStateFn();
        if (!started) throw redirect({ to: "/login", search: { reason: "restart", redirect: search.redirect } });
        if (started.next === "code") throw redirect({ href: nextAddress("code", search.redirect) });
        return { started };
    },
    head: ({ matches }) => pageHead(FACTOR_TEXT.setupTitle, matches),
    component: SetupPage,
});

const root = getRouteApi("__root__");

function SetupPage() {
    const { redirect: target } = Route.useSearch();
    const { started } = Route.useRouteContext();
    const { name } = root.useLoaderData();
    const router = useRouter();
    const toSignIn = (reason?: "restart") => {
        const search = new URLSearchParams();
        if (reason) search.set("reason", reason);
        if (target) search.set("redirect", target);
        router.history.push(`/login${search.size ? `?${search}` : ""}`);
    };
    return (
        <SetupFlow
            appName={name}
            needsPassword={started.needs_password}
            onDone={() => router.history.push(nextAddress("session", target))}
            onRestart={() => toSignIn("restart")}
            onStartOver={() => toSignIn()}
        />
    );
}
