import { offlineIcon } from "@hris/ui/offline-icon";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { AppError, errorText } from "@hris/web-core/app-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { Link, useRouter } from "@tanstack/react-router";
import { House, RotateCcw } from "lucide-react";
import { BrandPage } from "./brand-page";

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
        <BrandPage title={refused ? UI_TEXT.pageRefused : UI_TEXT.pageFailed}>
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
        </BrandPage>
    );
}

export function NotFoundPage() {
    return (
        <BrandPage title={UI_TEXT.pageMissing}>
            <HomeButton />
        </BrandPage>
    );
}
