import { safeRedirect } from "@hris/web-core/safe-redirect";
import { createFileRoute, redirect, useRouter } from "@tanstack/react-router";
import { PageTitle } from "#/features/session/components/page-title";
import { SignInForm } from "#/features/session/components/sign-in-form";
import { liveSessionFn } from "#/features/session/sign-in.functions";
import { SIGN_IN_TEXT } from "#/features/session/sign-in.labels";
import { signInSearch } from "#/features/session/sign-in.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(auth)/login/")({
    validateSearch: signInSearch,
    // A live session opens the start page instead (AC42). A dead cookie goes away and the page stays (AC35).
    beforeLoad: async () => {
        if (await liveSessionFn()) throw redirect({ to: "/" });
    },
    head: ({ matches }) => pageHead(SIGN_IN_TEXT.title, matches),
    component: SignInPage,
});

function SignInPage() {
    const { reason, redirect: target } = Route.useSearch();
    const router = useRouter();
    return (
        <>
            <PageTitle>{SIGN_IN_TEXT.title}</PageTitle>
            <SignInForm reason={reason} onSignedIn={() => router.history.push(safeRedirect(target))} />
        </>
    );
}
