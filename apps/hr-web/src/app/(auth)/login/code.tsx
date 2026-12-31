import { ShieldCheck } from "lucide-react";
import { createFileRoute, redirect, useRouter } from "@tanstack/react-router";
import { CodeForm } from "#/features/session/components/code-form";
import { PageTitle } from "#/features/session/components/page-title";
import { nextAddress } from "#/features/session/sign-in.address";
import { signInStateFn } from "#/features/session/sign-in.functions";
import { SIGN_IN_TEXT } from "#/features/session/sign-in.labels";
import { codeSearch } from "#/features/session/sign-in.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(auth)/login/code")({
    validateSearch: codeSearch,
    // UX only: the API checks the challenge itself. Without one the person starts again.
    beforeLoad: async ({ search }) => {
        const started = await signInStateFn();
        if (!started) throw redirect({ to: "/login", search: { reason: "restart", redirect: search.redirect } });
        if (started.next === "setup") throw redirect({ href: nextAddress("setup", search.redirect) });
        return { started };
    },
    head: ({ matches }) => pageHead(SIGN_IN_TEXT.codeTitle, matches),
    component: CodePage,
});

function CodePage() {
    const { redirect: target } = Route.useSearch();
    const { started } = Route.useRouteContext();
    const router = useRouter();
    const toSignIn = (reason?: "restart") => {
        const search = new URLSearchParams();
        if (reason) search.set("reason", reason);
        if (target) search.set("redirect", target);
        router.history.push(`/login${search.size ? `?${search}` : ""}`);
    };
    return (
        <>
            <PageTitle icon={ShieldCheck}>{SIGN_IN_TEXT.codeTitle}</PageTitle>
            <CodeForm
                needsPassword={started.needs_password}
                hasDevice={started.has_device}
                onDone={() => router.history.push(nextAddress("session", target))}
                onRestart={() => toSignIn("restart")}
                onStartOver={() => toSignIn()}
            />
        </>
    );
}
