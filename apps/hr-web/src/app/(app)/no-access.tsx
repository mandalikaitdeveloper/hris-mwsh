import { createFileRoute } from "@tanstack/react-router";
import { pageHead } from "#/lib/page-head";

/** A placeholder. T9 adds the second line and the button "Keluar". */
export const Route = createFileRoute("/(app)/no-access")({
    head: ({ matches }) => pageHead("Akun Anda belum memiliki akses ke Aplikasi HR", matches),
    component: NoAccessPlaceholder,
});

function NoAccessPlaceholder() {
    return <h1 className="text-2xl font-bold tracking-tight">Akun Anda belum memiliki akses ke Aplikasi HR</h1>;
}
