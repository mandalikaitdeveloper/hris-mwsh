import { ArrowRight, Lock, User } from "lucide-react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { PasswordField } from "@hris/ui/password-field";
import { TextField } from "@hris/ui/text-field";
import { AppError } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { useId, useState } from "react";
import { useForm } from "react-hook-form";
import { signInFn } from "../sign-in.functions";
import { SIGN_IN_TEXT } from "../sign-in.labels";
import { signInForm, type SignInValues } from "../sign-in.schema";
import { useSignedIn } from "./use-signed-in";

type Next = Awaited<ReturnType<typeof signInFn>>["next"];
type Props = { reason?: keyof typeof SIGN_IN_TEXT.alerts; onNext: (next: Next) => void };

export function SignInForm({ reason, onNext }: Props) {
    const hydrated = useHydrated();
    const signedIn = useSignedIn();
    const helpId = useId();
    const [help, setHelp] = useState(false);
    // Two alerts at once confuse: the first error takes the place of the reason for good.
    const [failed, setFailed] = useState(false);
    const form = useForm({ resolver: zodResolver(signInForm), defaultValues: { name: "", password: "" } });
    const send = useMutation({
        mutationFn: (data: SignInValues) => signInFn({ data }),
        onSuccess: ({ next }) => {
            signedIn(next === "session");
            onNext(next);
        },
        onError: (cause) => {
            setFailed(true);
            applyFormError(form, cause);
            // Only a refusal empties the password. After 429 or a lost answer the person sends it again.
            if (cause instanceof AppError && cause.status === 401) form.setValue("password", "");
            // Either value can be the wrong one, so both fields carry the mark. The text is below them.
            if (cause instanceof AppError && cause.code === "invalid_credentials") {
                form.setError("name", { type: "refused", message: "" });
                form.setError("password", { type: "refused", message: "" });
            }
        },
    });
    const busy = send.isPending || send.isSuccess;
    // While both fields carry the mark, each one names the alert as its reason (DS-A01).
    const alertId = useId();
    const describedBy = form.formState.errors.name?.type === "refused" ? alertId : undefined;
    return (
        <>
            {reason && !failed && <Alert tone="info">{SIGN_IN_TEXT.alerts[reason]}</Alert>}
            {/* `post`: a submit before the scripts run must put no value into the address. */}
            <form
                noValidate
                method="post"
                className="flex flex-col gap-5"
                // The mark of a refusal goes away when a value changes.
                onChange={() => {
                    if (form.getFieldState("name").error?.type === "refused") form.clearErrors(["name", "password"]);
                }}
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                <TextField
                    control={form.control}
                    name="name"
                    label="Email atau Nama Pengguna"
                    icon={User}
                    size="touch"
                    placeholder={SIGN_IN_TEXT.namePlaceholder}
                    autoComplete="username"
                    describedBy={describedBy}
                    autoCapitalize="none"
                    spellCheck={false}
                />
                <PasswordField
                    control={form.control}
                    name="password"
                    label="Kata Sandi"
                    icon={Lock}
                    size="touch"
                    autoComplete="current-password"
                    describedBy={describedBy}
                />
                <FormAlert id={alertId} icon={offlineIcon(form.formState.errors.root?.server)}>
                    {form.formState.errors.root?.server?.message}
                </FormAlert>
                <Button type="submit" size="lg" className="mt-1" disabled={!hydrated || busy}>
                    {busy ? "Memproses..." : "Masuk"}
                    <ArrowRight aria-hidden />
                </Button>
            </form>
            <Button
                variant="link"
                className="self-center"
                aria-expanded={help}
                aria-controls={helpId}
                onClick={() => setHelp(!help)}
            >
                {SIGN_IN_TEXT.forgotPasswordAsk}
            </Button>
            <p id={helpId} hidden={!help} className="text-body text-muted-foreground">
                {SIGN_IN_TEXT.forgotPassword}
            </p>
        </>
    );
}
