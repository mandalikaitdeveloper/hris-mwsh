import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { PasswordField } from "@hris/ui/password-field";
import { PasswordMeter } from "@hris/ui/password-meter";
import { AppError, isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { passwordStrength, type PasswordRules } from "@hris/web-core/password-strength";
import { PASSWORD_METER_TEXT, PASSWORD_RULE_TEXT } from "@hris/web-core/password-strength.labels";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { Building2, Lock, Save, Smartphone } from "lucide-react";
import { useEffect, useId, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { BrandPage } from "#/components/layout/brand-page";
import { redeemFn } from "../access.functions";
import { ACCESS_TEXT } from "../access.labels";
import { accessForm, type AccessValues, linkToken } from "../access.schema";

type Links = { employee: string; hr: string };

function AppButtons({ links }: { links: Links }) {
    // Plain links with a full load: the sign-in page starts without anything of this page.
    return (
        <div className="flex w-full flex-col gap-2">
            <Button asChild size="lg" className="px-2">
                <a href={links.employee}>
                    <Smartphone aria-hidden />
                    Masuk ke Aplikasi Karyawan
                </a>
            </Button>
            <Button asChild size="lg" variant="outline" className="px-2">
                <a href={links.hr}>
                    <Building2 aria-hidden />
                    Masuk ke Aplikasi HR
                </a>
            </Button>
        </div>
    );
}

/**
 * The token of the fragment, read once and removed from the address before any request (AB14). It lives in the memory
 * of the page only. `undefined` until the page has read it, "" without a usable one.
 */
function useLinkToken() {
    const [token, setToken] = useState<string>();
    useEffect(() => {
        const found = window.location.hash.slice(1);
        if (window.location.href.includes("#")) {
            const { pathname, search } = window.location;
            window.history.replaceState(window.history.state, "", pathname + search);
        }
        // The effect runs twice in development: the second run finds no fragment and keeps the first value. The state
        // is set after the effect; the address is clean already.
        const usable = linkToken.safeParse(found).success ? found : "";
        queueMicrotask(() => setToken((previous) => previous ?? usable));
        // A second link pasted into this tab changes the fragment only. A full load reads it and removes it (AB14).
        const again = () => {
            if (window.location.hash) window.location.reload();
        };
        window.addEventListener("hashchange", again);
        return () => window.removeEventListener("hashchange", again);
    }, []);
    return token;
}

export function AccessPage({ links }: { links: Links }) {
    const hydrated = useHydrated();
    const token = useLinkToken();
    const [lost, setLost] = useState(false);
    const form = useForm({ resolver: zodResolver(accessForm), defaultValues: { password: "" } });
    const strength = passwordStrength(useWatch({ control: form.control, name: "password" }));
    const rulesId = useId();
    const send = useMutation({
        mutationFn: ({ password }: AccessValues) => redeemFn({ data: { token: token ?? "", password } }),
        onError: (cause) => {
            if (cause instanceof AppError && cause.status === 404) return; // the dead link replaces the form
            // No answer: the password may be saved. The page never sends it again by itself.
            if (isUncertain(cause)) setLost(true);
            else applyFormError(form, cause);
        },
    });
    const dead = token === "" || (send.error instanceof AppError && send.error.status === 404);
    // The API knows rules that the page cannot, as the own name. Its refusal stays until the text changes, and the
    // meter never calls that text strong.
    const level = form.formState.errors.password?.type === "server" ? 1 : strength.level;

    if (send.isSuccess)
        return (
            <BrandPage title={ACCESS_TEXT.savedTitle}>
                <p className="text-body">{ACCESS_TEXT.saved}</p>
                <AppButtons links={links} />
                <p className="text-help text-muted-foreground">{ACCESS_TEXT.hrOnly}</p>
            </BrandPage>
        );
    if (dead)
        return (
            <BrandPage title={ACCESS_TEXT.deadTitle}>
                <p className="text-body">{lost ? ACCESS_TEXT.deadAfterLost : ACCESS_TEXT.dead}</p>
                {lost && <AppButtons links={links} />}
            </BrandPage>
        );
    // A lost answer of this try or of an earlier one. A new try hides it until its answer.
    const noAnswer = lost && send.isError && isUncertain(send.error);
    return (
        <BrandPage title={ACCESS_TEXT.title}>
            {/* `post`: a submit before the scripts run must put no value into the address. */}
            <form
                noValidate
                method="post"
                className="flex flex-col gap-5"
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                <div className="flex flex-col gap-2">
                    <PasswordField
                        control={form.control}
                        name="password"
                        label="Kata Sandi Baru"
                        icon={Lock}
                        size="touch"
                        autoComplete="new-password"
                        // 12px as the meter below it; `text-help` is 14px in this app.
                        help={<span className="block text-xs">{PASSWORD_METER_TEXT.hint}</span>}
                        describedBy={rulesId}
                        enterKeyHint="done"
                        // An answer belongs to the text that went: a refusal never lands on another one.
                        readOnly={send.isPending}
                    />
                    <PasswordMeter
                        id={rulesId}
                        level={level}
                        label={PASSWORD_METER_TEXT.levels[level]}
                        rules={Object.entries(PASSWORD_RULE_TEXT).map(([rule, text]) => ({
                            text,
                            met: strength.rules[rule as keyof PasswordRules],
                        }))}
                    />
                </div>
                <FormAlert icon={offlineIcon(form.formState.errors.root?.server)}>
                    {form.formState.errors.root?.server?.message}
                </FormAlert>
                <FormAlert icon={offlineIcon(send.error)}>
                    {noAnswer && (
                        <>
                            <p>{ACCESS_TEXT.lost}</p>
                            <AppButtons links={links} />
                        </>
                    )}
                </FormAlert>
                <Button
                    type="submit"
                    size="lg"
                    className="mt-1"
                    disabled={!hydrated || token === undefined || send.isPending}
                >
                    <Save aria-hidden />
                    {send.isPending ? "Memproses..." : "Simpan"}
                </Button>
            </form>
        </BrandPage>
    );
}
