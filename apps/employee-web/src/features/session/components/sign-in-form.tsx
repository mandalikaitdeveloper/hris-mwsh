import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { PasswordField } from "@hris/ui/password-field";
import { TextField } from "@hris/ui/text-field";
import { AppError } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { CircleHelp, Lock, LogIn, User } from "lucide-react";
import { useId, useState } from "react";
import { useForm } from "react-hook-form";
import { TAB_APP } from "#/lib/tab-channel";
import { signInFn } from "../sign-in.functions";
import { SIGN_IN_TEXT } from "../sign-in.labels";
import { signInForm, type SignInValues } from "../sign-in.schema";

type Props = { reason?: keyof typeof SIGN_IN_TEXT.alerts; onSignedIn: () => void };

export function SignInForm({ reason, onSignedIn }: Props) {
    const hydrated = useHydrated();
    const queryClient = useQueryClient();
    const helpId = useId();
    const [help, setHelp] = useState(false);
    // The reason of the visit is old news once a try has its own answer.
    const [answered, setAnswered] = useState(false);
    const form = useForm({ resolver: zodResolver(signInForm), defaultValues: { name: "", password: "" } });
    const send = useMutation({
        mutationFn: (data: SignInValues) => signInFn({ data }),
        onSuccess: () => {
            // Nothing of an older person stays, and the other tabs of this app load again (FD10, AB16).
            queryClient.clear();
            createTabSync(TAB_APP, "", () => {}).ended();
            onSignedIn();
        },
        onError: (cause) => {
            setAnswered(true);
            applyFormError(form, cause);
            // Only a refusal empties the password. After 429 or a lost answer the person sends it again.
            if (cause instanceof AppError && cause.status === 401) form.setValue("password", "");
        },
    });
    const busy = send.isPending || send.isSuccess;
    return (
        <>
            {reason && !answered && <Alert tone="info">{SIGN_IN_TEXT.alerts[reason]}</Alert>}
            {/* `post`: a submit before the scripts run must put no value into the address. */}
            <form
                noValidate
                method="post"
                className="flex flex-col gap-4"
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                <TextField
                    control={form.control}
                    name="name"
                    label="Email atau Nama Pengguna"
                    icon={User}
                    size="touch"
                    autoComplete="username"
                    autoCapitalize="none"
                    spellCheck={false}
                    enterKeyHint="next"
                />
                <PasswordField
                    control={form.control}
                    name="password"
                    label="Kata Sandi"
                    icon={Lock}
                    size="touch"
                    autoComplete="current-password"
                    enterKeyHint="go"
                />
                <FormAlert icon={offlineIcon(form.formState.errors.root?.server)}>
                    {form.formState.errors.root?.server?.message}
                </FormAlert>
                <Button type="submit" size="lg" disabled={!hydrated || busy}>
                    <LogIn aria-hidden />
                    {busy ? "Memproses..." : "Masuk"}
                </Button>
            </form>
            <Button
                variant="link"
                size="lg"
                className="self-center text-muted-foreground"
                aria-expanded={help}
                aria-controls={helpId}
                onClick={() => setHelp(!help)}
            >
                <CircleHelp aria-hidden />
                {SIGN_IN_TEXT.forgotPasswordAsk}
            </Button>
            <p id={helpId} hidden={!help} className="text-help text-muted-foreground">
                {SIGN_IN_TEXT.forgotPassword}
            </p>
        </>
    );
}
