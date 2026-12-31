import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { IconTitle } from "@hris/ui/icon-title";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, Building2, LogOut, WifiOff } from "lucide-react";
import { InstallInvitation } from "#/components/layout/install-invitation";
import type { RouterContext } from "#/lib/router-context";
import { TAB_APP } from "#/lib/tab-channel";
import { signOutFn } from "../session.functions";
import type { CurrentSession } from "../session.server";
import { PageTitle } from "./page-title";

type Props = { session: CurrentSession; appName: string; tabs: RouterContext["tabs"] };

const offline = (cause: unknown) => cause instanceof AppError && cause.code === "no_connection";

export function StartPage({ session, appName, tabs }: Props) {
    const queryClient = useQueryClient();
    /** A full load: nothing of the person stays in memory (FS14), and the other tabs load again (BR36). */
    function leave() {
        queryClient.clear();
        (tabs.current ?? createTabSync(TAB_APP, "", () => {})).ended();
        // The browser can bring this page back as it was. It then loads again and the server decides (AB17).
        window.addEventListener("pageshow", (event) => {
            if ((event as PageTransitionEvent).persisted) window.location.reload(); // reason: a `pageshow` event
        });
        window.location.replace("/login");
    }
    const signOut = useMutation({
        mutationFn: () => signOutFn(),
        onSuccess: leave,
        // Without a network the request never left, so the session lives. Any other failure removed the cookie.
        onError: (cause) => {
            if (!offline(cause)) leave();
        },
    });
    return (
        <>
            <header className="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-card px-[min(1rem,5vw)] py-2">
                <p className="text-body min-w-0 font-semibold">{appName}</p>
                <Button
                    variant="ghost"
                    size="lg"
                    className="text-muted-foreground"
                    disabled={signOut.isPending || signOut.isSuccess}
                    onClick={() => signOut.mutate()}
                >
                    <LogOut aria-hidden />
                    Keluar
                </Button>
            </header>
            <main className="flex flex-col gap-4 p-[min(1rem,5vw)]">
                <section className="rounded-md border border-border bg-card p-[min(1rem,5vw)]">
                    <IconTitle icon={Building2}>
                        <PageTitle>{UI_TEXT.greeting(session.name)}</PageTitle>
                        <p className="text-help text-muted-foreground">{session.company_name}</p>
                    </IconTitle>
                </section>
                {offline(signOut.error) && <Alert icon={WifiOff}>{errorText(signOut.error)}</Alert>}
                {session.hr_app_href && (
                    // A full row: the arrow says that it opens another place.
                    <Button
                        asChild
                        variant="outline"
                        size="lg"
                        className="w-full justify-start p-[min(1rem,5vw)] wrap-anywhere"
                    >
                        <a href={session.hr_app_href}>
                            <Building2 aria-hidden />
                            <span className="min-w-0 flex-1 text-left">Buka Aplikasi HR</span>
                            <ArrowRight aria-hidden />
                        </a>
                    </Button>
                )}
                <InstallInvitation />
            </main>
        </>
    );
}
