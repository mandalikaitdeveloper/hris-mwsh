import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, Building2, LogOut, WifiOff } from "lucide-react";
import { BrandPage } from "#/components/layout/brand-page";
import { InstallInvitation } from "#/components/layout/install-invitation";
import type { RouterContext } from "#/lib/router-context";
import { TAB_APP } from "#/lib/tab-channel";
import { signOutFn } from "../session.functions";
import type { CurrentSession } from "../session.server";

type Props = { session: CurrentSession; tabs: RouterContext["tabs"] };

const offline = (cause: unknown) => cause instanceof AppError && cause.code === "no_connection";

export function StartPage({ session, tabs }: Props) {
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
        <BrandPage
            title={UI_TEXT.greeting(session.name)}
            titleEnd={session.name}
            text={session.company_name}
            action={
                <Button
                    variant="band"
                    size="lg"
                    className="min-h-11"
                    disabled={signOut.isPending || signOut.isSuccess}
                    onClick={() => signOut.mutate()}
                >
                    <LogOut aria-hidden />
                    Keluar
                </Button>
            }
        >
            {offline(signOut.error) && <Alert icon={WifiOff}>{errorText(signOut.error)}</Alert>}
            {session.hr_app_href && (
                // A full row: the arrow says that it opens another place.
                <Button asChild variant="outline" size="lg" className="w-full justify-start">
                    <a href={session.hr_app_href}>
                        <Building2 aria-hidden />
                        <span className="min-w-0 flex-1 text-left">Buka Aplikasi HR</span>
                        <ArrowRight aria-hidden />
                    </a>
                </Button>
            )}
            <InstallInvitation />
        </BrandPage>
    );
}
