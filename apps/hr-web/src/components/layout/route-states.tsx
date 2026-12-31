import type { LucideIcon } from "lucide-react";
import { CircleAlert, House, RotateCcw, SearchX, ShieldX } from "lucide-react";
import { offlineIcon } from "@hris/ui/offline-icon";
import { IconTitle } from "@hris/ui/icon-title";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { Link, useRouter } from "@tanstack/react-router";
import { type ReactNode, use } from "react";
import { Frame } from "./frame";
import { SessionContext } from "./session-context";

/** Outside the shell there is no session context: the page stands in the brand frame. */
const useFramed = () => !use(SessionContext);

/** Inside the shell the title stands beside an icon. Outside it there is no shell, so the brand frame holds it. */
function StatePage({ icon, title, children }: { icon: LucideIcon; title: string; children: ReactNode }) {
    if (useFramed()) return <Frame title={title}>{children}</Frame>;
    return (
        <section className="flex flex-col gap-4 p-6">
            <IconTitle icon={icon}>
                <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
            </IconTitle>
            {children}
        </section>
    );
}

/** Never shows a raw message: `errorText` knows only our own texts (FS06). */
export function RouteError({ error }: { error: unknown }) {
    const router = useRouter();
    const framed = useFramed();
    const refused = error instanceof AppError && error.status === 403;
    return (
        <StatePage icon={refused ? ShieldX : CircleAlert} title={refused ? UI_TEXT.pageRefused : UI_TEXT.pageFailed}>
            <Alert icon={offlineIcon(error)}>
                {errorText(error)}
                {!refused && (
                    // `invalidate` runs the loader again. `reset` alone does not.
                    <Button variant="outline" size={framed ? "lg" : "default"} onClick={() => void router.invalidate()}>
                        <RotateCcw aria-hidden />
                        Coba Lagi
                    </Button>
                )}
            </Alert>
        </StatePage>
    );
}

export function NotFoundPage() {
    const framed = useFramed();
    return (
        <StatePage icon={SearchX} title={UI_TEXT.pageMissing}>
            <Button asChild variant="outline" size={framed ? "lg" : "default"} className="self-start">
                <Link to="/">
                    <House aria-hidden />
                    Ke Beranda
                </Link>
            </Button>
        </StatePage>
    );
}
