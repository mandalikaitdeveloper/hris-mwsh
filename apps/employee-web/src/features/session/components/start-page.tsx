import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useMutation, useQueryClient } from "@tanstack/react-query";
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
            <header className="flex items-center justify-between gap-2 border-b border-border bg-card px-4 py-2">
                <p className="text-sm font-semibold">{appName}</p>
                <Button
                    variant="ghost"
                    size="lg"
                    className="text-muted-foreground"
                    disabled={signOut.isPending || signOut.isSuccess}
                    onClick={() => signOut.mutate()}
                >
                    Keluar
                </Button>
            </header>
            <main className="flex flex-col gap-4 p-4">
                <PageTitle>{UI_TEXT.greeting(session.name)}</PageTitle>
                <p className="text-sm text-muted-foreground">{session.company_name}</p>
                {offline(signOut.error) && <Alert>{errorText(signOut.error)}</Alert>}
                {session.hr_app_href && (
                    <Button asChild size="lg">
                        <a href={session.hr_app_href}>Buka Aplikasi HR</a>
                    </Button>
                )}
                <InstallInvitation />
            </main>
        </>
    );
}
