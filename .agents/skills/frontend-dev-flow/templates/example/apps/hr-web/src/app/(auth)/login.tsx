import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-parts";
import { TextField } from "@hris/ui/text-field";
import { applyFormError } from "@hris/web-core/form-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { safeRedirect } from "@hris/web-core/safe-redirect";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { signInFn } from "#/features/session/session.functions";
import { signInForm, signInSearch } from "#/features/session/session.schema";

export const Route = createFileRoute("/(auth)/login")({
    validateSearch: signInSearch,
    head: () => ({ meta: [{ title: "Masuk · HRIS" }] }),
    component: SignInPage,
});

function SignInPage() {
    const { reason, redirect } = Route.useSearch();
    const router = useRouter();
    const queryClient = useQueryClient();
    const form = useForm({ resolver: zodResolver(signInForm), defaultValues: { email: "", password: "" } });
    const signIn = useMutation({
        mutationFn: signInFn,
        onSuccess: () => {
            queryClient.clear(); // a tab can see two accounts (FD05)
            router.history.push(safeRedirect(redirect));
        },
        onError: (cause) => applyFormError(form, cause),
    });
    return (
        <main className="grid min-h-dvh place-items-center p-4">
            <form
                noValidate
                method="post" // a submit before hydration must not put the password into the URL
                onSubmit={form.handleSubmit((data) => signIn.mutateAsync({ data }).catch(() => {}))}
                className="flex w-full max-w-sm flex-col gap-4 rounded-md border border-border bg-card p-6"
            >
                <h1 className="text-2xl font-bold">Masuk</h1>
                {reason === "ended" && <Alert tone="info">{UI_TEXT.sessionEnded}</Alert>}
                <TextField control={form.control} name="email" label="Email" type="email" autoComplete="username" />
                <TextField
                    control={form.control}
                    name="password"
                    label="Kata Sandi"
                    type="password"
                    autoComplete="current-password"
                />
                <FormAlert>{form.formState.errors.root?.server?.message}</FormAlert>
                <Button type="submit" disabled={signIn.isPending}>
                    {signIn.isPending ? "Memproses..." : "Masuk"}
                </Button>
            </form>
        </main>
    );
}
