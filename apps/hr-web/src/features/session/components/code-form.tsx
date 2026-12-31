import { ArrowRight, CircleHelp, KeyRound, Lock, RotateCcw, ShieldCheck } from "lucide-react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { CheckboxField } from "@hris/ui/checkbox-field";
import { CodeField } from "@hris/ui/code-field";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { PasswordField } from "@hris/ui/password-field";
import { AppError } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { finishWithCodeFn, startOverFn } from "../sign-in.functions";
import { CODE_ERRORS, SIGN_IN_TEXT } from "../sign-in.labels";
import { codeFields, type CodeRequest, type CodeValues, type CodeWay } from "../sign-in.schema";
import { useSignedIn } from "./use-signed-in";

type Props = {
    needsPassword: boolean;
    hasDevice: boolean;
    onDone: () => void;
    onRestart: () => void;
    onStartOver: () => void;
};

function request(way: CodeWay, needsPassword: boolean, values: CodeValues): CodeRequest {
    const password = needsPassword ? values.password : undefined;
    if (way === "password") return { way, password: values.password };
    if (way === "recovery") return { way, code: values.code, password };
    return { way, code: values.code, password, trust_device: values.trust_device };
}

export function CodeForm({ needsPassword, hasDevice, onDone, onRestart, onStartOver }: Props) {
    const hydrated = useHydrated();
    const signedIn = useSignedIn();
    // A trusted browser needs the password alone when the API asks for it (AC32).
    const [way, setWay] = useState<CodeWay>(hasDevice && needsPassword ? "password" : "totp");
    const form = useForm<CodeValues>({
        resolver: zodResolver(codeFields(way, needsPassword)),
        defaultValues: { code: "", password: "", trust_device: false },
    });
    const send = useMutation({
        mutationFn: (values: CodeValues) => finishWithCodeFn({ data: request(way, needsPassword, values) }),
        onSuccess: ({ next }) => {
            if (next === "restart") return onRestart();
            signedIn();
            onDone();
        },
        onError: (cause) => {
            applyFormError(form, cause, CODE_ERRORS);
            if (!(cause instanceof AppError) || cause.status !== 401) return;
            form.setValue("password", "");
            if (way === "password") setWay("totp"); // the trust of the device can be over
        },
    });
    const startOver = useMutation({
        mutationFn: () => startOverFn(),
        onSuccess: onStartOver,
        onError: (cause) => applyFormError(form, cause),
    });
    const switchTo = (next: CodeWay) => {
        setWay(next);
        form.setValue("code", "");
        form.clearErrors();
    };
    const busy = send.isPending || send.isSuccess;
    return (
        <>
            <form
                noValidate
                method="post"
                className="flex flex-col gap-5"
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                {needsPassword && (
                    <PasswordField
                        control={form.control}
                        name="password"
                        label="Kata Sandi"
                        icon={Lock}
                        size="touch"
                        autoComplete="current-password"
                        help={SIGN_IN_TEXT.passwordHelp}
                    />
                )}
                {way !== "password" && (
                    <CodeField
                        control={form.control}
                        name="code"
                        label="Kode Verifikasi"
                        icon={ShieldCheck}
                        size="touch"
                        mode={way}
                        help={way === "totp" ? SIGN_IN_TEXT.codeHelp : SIGN_IN_TEXT.recoveryHelp}
                    />
                )}
                {way === "totp" && (
                    <CheckboxField
                        control={form.control}
                        name="trust_device"
                        label="Percayai perangkat ini selama 30 hari"
                        help={SIGN_IN_TEXT.trustHelp}
                    />
                )}
                <FormAlert icon={offlineIcon(form.formState.errors.root?.server)}>
                    {form.formState.errors.root?.server?.message}
                </FormAlert>
                <Button type="submit" size="lg" className="mt-1" disabled={!hydrated || busy}>
                    {busy ? "Memproses..." : "Lanjut"}
                    <ArrowRight aria-hidden />
                </Button>
            </form>
            <div className="flex flex-wrap justify-between gap-2">
                <Button
                    variant="link"
                    className="px-0 text-muted-foreground"
                    disabled={!hydrated || busy}
                    onClick={() => switchTo(way === "totp" ? "recovery" : "totp")}
                >
                    {way === "totp" ? <KeyRound aria-hidden /> : <ShieldCheck aria-hidden />}
                    {way === "totp" ? "Pakai kode cadangan" : "Pakai kode verifikasi"}
                </Button>
                <Button
                    variant="link"
                    className="px-0 text-muted-foreground"
                    disabled={!hydrated || busy || startOver.isPending}
                    onClick={() => startOver.mutate()}
                >
                    <RotateCcw aria-hidden />
                    Masuk dari Awal
                </Button>
            </div>
            <p className="flex items-start gap-2 text-help text-muted-foreground">
                <CircleHelp aria-hidden className="size-4 shrink-0" />
                {SIGN_IN_TEXT.lostPhone}
            </p>
        </>
    );
}
