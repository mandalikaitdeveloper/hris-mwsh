import { ArrowRight, Lock, ShieldCheck, Smartphone } from "lucide-react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { CodeField } from "@hris/ui/code-field";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { PasswordField } from "@hris/ui/password-field";
import { AppError } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { Fragment, type ReactNode, useId } from "react";
import { useForm } from "react-hook-form";
import { confirmFactorFn } from "../second-factor.functions";
import { FACTOR_TEXT } from "../second-factor.labels";
import { confirmFields, type ConfirmValues } from "../second-factor.schema";
import { CODE_ERRORS } from "../sign-in.labels";
import { CopyButton } from "./copy-button";
import { QrCode } from "./qr-code";
import { useSignedIn } from "./use-signed-in";

type Props = {
    factor: { secret: string; otpauth_url: string };
    needsPassword: boolean;
    onCodes: (codes: string[]) => void;
    onRestart: () => void;
    /** Answers whether it took the failure over: the save may have happened (DS-M07). */
    onFailure: (cause: unknown) => boolean;
};

/** One numbered block. The list gives the number to a screen reader, so the drawn one is hidden. */
function Step({ number, children }: { number: number; children: ReactNode }) {
    return (
        <li className="flex gap-3">
            <span
                aria-hidden
                className="grid size-6 shrink-0 place-items-center rounded-full bg-primary/10 text-help font-bold text-primary"
            >
                {number}
            </span>
            <div className="min-w-0 flex-1">{children}</div>
        </li>
    );
}

/** The three steps of the setup and the first code. */
export function SetupForm({ factor, needsPassword, onCodes, onRestart, onFailure }: Props) {
    const hydrated = useHydrated();
    const signedIn = useSignedIn();
    const scanId = useId();
    const form = useForm<ConfirmValues>({
        resolver: zodResolver(confirmFields(needsPassword)),
        defaultValues: { code: "", password: "" },
    });
    const send = useMutation({
        // The codes go to the state of the page and stay out of the mutation cache.
        mutationFn: async ({ code, password }: ConfirmValues) => {
            const answer = await confirmFactorFn({ data: { code, password: needsPassword ? password : undefined } });
            if (answer.next === "restart") return onRestart();
            // No guard may run from here on: the session is live, and the codes are still on the screen.
            signedIn();
            onCodes(answer.recovery_codes);
        },
        onError: (cause) => {
            if (onFailure(cause)) return;
            applyFormError(form, cause, CODE_ERRORS);
            if (cause instanceof AppError && cause.status === 401) form.setValue("password", "");
        },
    });
    const busy = send.isPending || send.isSuccess;
    // FS03: an address of another scheme gives no link.
    const appLink = factor.otpauth_url.startsWith("otpauth://") ? factor.otpauth_url : undefined;
    return (
        <ol className="flex flex-col gap-5 text-body">
            <Step number={1}>
                <p>{FACTOR_TEXT.stepInstall}</p>
            </Step>
            <Step number={2}>
                <p id={scanId}>{FACTOR_TEXT.stepScan}</p>
                <div className="flex flex-col items-start gap-2 pt-2">
                    <QrCode value={factor.otpauth_url} labelledBy={scanId} />
                    <p className="text-muted-foreground">{FACTOR_TEXT.byHand}</p>
                    <div className="flex flex-wrap items-center gap-2">
                        <code className="min-w-0 font-mono">
                            {/* A line breaks between the groups only: a person types one group at a time. */}
                            {factor.secret.match(/.{1,4}/g)?.map((group, index) => (
                                <Fragment key={index}>
                                    {index > 0 && " "}
                                    <span className="whitespace-nowrap">{group}</span>
                                </Fragment>
                            ))}
                        </code>
                        <CopyButton text={factor.secret} done={FACTOR_TEXT.keyCopied} />
                    </div>
                    {appLink && (
                        <Button asChild variant="outline" className="sm:hidden">
                            <a href={appLink}>
                                <Smartphone aria-hidden />
                                {FACTOR_TEXT.openApp}
                            </a>
                        </Button>
                    )}
                </div>
            </Step>
            <Step number={3}>
                <p className="pb-2">{FACTOR_TEXT.stepCode}</p>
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
                        />
                    )}
                    <CodeField
                        control={form.control}
                        name="code"
                        label="Kode Verifikasi"
                        icon={ShieldCheck}
                        size="touch"
                    />
                    <FormAlert icon={offlineIcon(form.formState.errors.root?.server)}>
                        {form.formState.errors.root?.server?.message}
                    </FormAlert>
                    <Button type="submit" size="lg" className="mt-1" disabled={!hydrated || busy}>
                        {busy ? "Memproses..." : "Lanjut"}
                        <ArrowRight aria-hidden />
                    </Button>
                </form>
            </Step>
        </ol>
    );
}
