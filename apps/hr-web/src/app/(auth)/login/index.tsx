import { createFileRoute } from "@tanstack/react-router";
import { pageHead } from "#/lib/page-head";

/** A placeholder. The sign-in form, its search schema, and its alerts come with T7. */
export const Route = createFileRoute("/(auth)/login/")({
    head: ({ matches }) => pageHead("Masuk", matches),
    component: SignInPlaceholder,
});

function SignInPlaceholder() {
    return <h1 className="text-2xl font-bold tracking-tight">Masuk ke Aplikasi HR</h1>;
}
