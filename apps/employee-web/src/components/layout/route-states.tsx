import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { IconTitle } from "@hris/ui/icon-title";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { Link, useRouter } from "@tanstack/react-router";
import { CircleAlert, House, RotateCcw, SearchX, ShieldX, WifiOff } from "lucide-react";

/** Never shows a raw message: `errorText` knows only our own texts (FS06). The buttons are touch targets (DS-EMP03). */
export function RouteError({ error }: { error: unknown }) {
    const router = useRouter();
    const refused = error instanceof AppError && error.status === 403;
    return (
        <section className="flex flex-col gap-4 p-4">
            <IconTitle icon={refused ? ShieldX : CircleAlert}>
                <h1 className="text-2xl font-bold tracking-tight">
                    {refused ? UI_TEXT.pageRefused : UI_TEXT.pageFailed}
                </h1>
            </IconTitle>
            <Alert icon={error instanceof AppError && error.code === "no_connection" ? WifiOff : undefined}>
                {errorText(error)}
                {!refused && (
                    // `invalidate` runs the loader again. `reset` alone does not.
                    <Button variant="outline" size="lg" onClick={() => void router.invalidate()}>
                        <RotateCcw aria-hidden />
                        Coba Lagi
                    </Button>
                )}
            </Alert>
        </section>
    );
}

export function NotFoundPage() {
    return (
        <section className="flex flex-col items-start gap-4 p-4">
            <IconTitle icon={SearchX}>
                <h1 className="text-2xl font-bold tracking-tight">{UI_TEXT.pageMissing}</h1>
            </IconTitle>
            <Button asChild variant="outline" size="lg">
                <Link to="/">
                    <House aria-hidden />
                    Ke Beranda
                </Link>
            </Button>
        </section>
    );
}
