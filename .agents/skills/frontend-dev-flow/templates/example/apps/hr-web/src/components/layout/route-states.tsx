import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { AppError, errorText } from "@hris/web-core/app-error";
import { Link, useRouter } from "@tanstack/react-router";

/** Never shows a raw message: `errorText` knows only our own texts (FS06). */
export function RouteError({ error }: { error: unknown }) {
    const router = useRouter();
    const refused = error instanceof AppError && error.status === 403;
    return (
        <section className="flex flex-col gap-4 p-6">
            <h1 className="text-2xl font-bold">{refused ? "Akses ditolak" : "Halaman belum bisa dimuat"}</h1>
            <Alert>
                {errorText(error)}
                {!refused && (
                    // `invalidate` runs the loader again. `reset` alone does not.
                    <Button variant="outline" onClick={() => void router.invalidate()}>
                        Coba Lagi
                    </Button>
                )}
            </Alert>
        </section>
    );
}

export function NotFoundPage() {
    return (
        <section className="flex flex-col items-start gap-4 p-6">
            <h1 className="text-2xl font-bold">Halaman tidak ditemukan</h1>
            <Button asChild variant="outline">
                <Link to="/">Ke beranda</Link>
            </Button>
        </section>
    );
}
