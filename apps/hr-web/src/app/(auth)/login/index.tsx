import { LogIn } from "lucide-react";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { PageTitle } from "#/features/session/components/page-title";
import { SignInForm } from "#/features/session/components/sign-in-form";
import { nextAddress } from "#/features/session/sign-in.address";
import { SIGN_IN_TEXT } from "#/features/session/sign-in.labels";
import { signInSearch } from "#/features/session/sign-in.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(auth)/login/")({
    validateSearch: signInSearch,
    head: ({ matches }) => pageHead("Masuk", matches),
    component: SignInPage,
});

function SignInPage() {
    const { reason, redirect } = Route.useSearch();
    const router = useRouter();
    return (
        <>
            <PageTitle icon={LogIn}>{SIGN_IN_TEXT.title}</PageTitle>
            <SignInForm reason={reason} onNext={(next) => router.history.push(nextAddress(next, redirect))} />
        </>
    );
}
