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
import { ArrowRight, Lock, User } from "lucide-react";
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
            if (cause instanceof AppError && cause.status === 401) {
                form.setValue("password", "");
                // The answer does not say which one is wrong: both get the border of an error, without a text of their own.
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
            {reason && !answered && <Alert tone="info">{SIGN_IN_TEXT.alerts[reason]}</Alert>}
            {/* `post`: a submit before the scripts run must put no value into the address. */}
            <form
                noValidate
                method="post"
                className="flex flex-col gap-5"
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
                    placeholder="nama@perusahaan.com"
                    size="touch"
                    autoComplete="username"
                    describedBy={describedBy}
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
                    describedBy={describedBy}
                    enterKeyHint="go"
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
                size="lg"
                className="self-center"
                aria-expanded={help}
                aria-controls={helpId}
                onClick={() => setHelp(!help)}
            >
                {SIGN_IN_TEXT.forgotPasswordAsk}
            </Button>
            <p id={helpId} hidden={!help} className="text-help text-muted-foreground">
                {SIGN_IN_TEXT.forgotPassword}
            </p>
        </>
    );
}
