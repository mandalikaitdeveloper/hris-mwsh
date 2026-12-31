import { offlineIcon } from "@hris/ui/offline-icon";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { IconTitle } from "@hris/ui/icon-title";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { Link, useRouter } from "@tanstack/react-router";
import { CircleAlert, House, RotateCcw, SearchX, ShieldX } from "lucide-react";
import { BrandCard } from "./sign-in-card";

function HomeButton() {
    return (
        <Button asChild variant="outline" size="lg">
            <Link to="/">
                <House aria-hidden />
                Ke Beranda
            </Link>
        </Button>
    );
}

/** Never shows a raw message: `errorText` knows only our own texts (FS06). The buttons are touch targets (DS-EMP03). */
export function RouteError({ error }: { error: unknown }) {
    const router = useRouter();
    const refused = error instanceof AppError && error.status === 403;
    return (
        <BrandCard>
            <IconTitle icon={refused ? ShieldX : CircleAlert}>
                <h1 className="text-2xl font-bold tracking-tight">
                    {refused ? UI_TEXT.pageRefused : UI_TEXT.pageFailed}
                </h1>
            </IconTitle>
            <Alert icon={offlineIcon(error)}>{errorText(error)}</Alert>
            {refused ? (
                <HomeButton />
            ) : (
                // `invalidate` runs the loader again. `reset` alone does not.
                <Button variant="outline" size="lg" onClick={() => void router.invalidate()}>
                    <RotateCcw aria-hidden />
                    Coba Lagi
                </Button>
            )}
        </BrandCard>
    );
}

export function NotFoundPage() {
    return (
        <BrandCard>
            <IconTitle icon={SearchX}>
                <h1 className="text-2xl font-bold tracking-tight">{UI_TEXT.pageMissing}</h1>
            </IconTitle>
            <HomeButton />
        </BrandCard>
    );
}
