import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { IconTitle } from "@hris/ui/icon-title";
import { PasswordField } from "@hris/ui/password-field";
import { AppError, isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { Building2, CircleCheck, Lock, Save, Smartphone, Unlink } from "lucide-react";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { PageTitle } from "#/features/session/components/page-title";
import { redeemFn } from "../access.functions";
import { ACCESS_TEXT } from "../access.labels";
import { accessForm, type AccessValues, linkToken } from "../access.schema";

type Links = { employee: string; hr: string };

function AppButtons({ links }: { links: Links }) {
    // Plain links with a full load: the sign-in page starts without anything of this page.
    return (
        <div className="flex w-full flex-col gap-2">
            <Button asChild size="lg" className="wrap-anywhere">
                <a href={links.employee}>
                    <Smartphone aria-hidden />
                    Masuk ke Aplikasi Karyawan
                </a>
            </Button>
            <Button asChild size="lg" variant="outline" className="wrap-anywhere">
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

    if (send.isSuccess)
        return (
            <>
                <IconTitle icon={CircleCheck}>
                    <PageTitle key="saved">{ACCESS_TEXT.savedTitle}</PageTitle>
                </IconTitle>
                <p className="text-body">{ACCESS_TEXT.saved}</p>
                <AppButtons links={links} />
                <p className="text-help text-muted-foreground">{ACCESS_TEXT.hrOnly}</p>
            </>
        );
    if (dead)
        return (
            <>
                <IconTitle icon={Unlink}>
                    <PageTitle key="dead">{ACCESS_TEXT.deadTitle}</PageTitle>
                </IconTitle>
                <p className="text-body">{lost ? ACCESS_TEXT.deadAfterLost : ACCESS_TEXT.dead}</p>
                {lost && <AppButtons links={links} />}
            </>
        );
    // A lost answer of this try or of an earlier one. A new try hides it until its answer.
    const noAnswer = lost && send.isError && isUncertain(send.error);
    return (
        <>
            <IconTitle icon={Lock}>
                <PageTitle key="form">{ACCESS_TEXT.title}</PageTitle>
            </IconTitle>
            {/* `post`: a submit before the scripts run must put no value into the address. */}
            <form
                noValidate
                method="post"
                className="flex flex-col gap-4"
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                <PasswordField
                    control={form.control}
                    name="password"
                    label="Kata Sandi Baru"
                    icon={Lock}
                    size="touch"
                    autoComplete="new-password"
                    help={ACCESS_TEXT.help}
                    enterKeyHint="done"
                />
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
                <Button type="submit" size="lg" disabled={!hydrated || token === undefined || send.isPending}>
                    <Save aria-hidden />
                    {send.isPending ? "Memproses..." : "Simpan"}
                </Button>
            </form>
        </>
    );
}
