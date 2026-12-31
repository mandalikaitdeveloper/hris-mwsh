import { createFileRoute, getRouteApi, useRouter } from "@tanstack/react-router";
import { NewCodes } from "#/features/session/components/new-codes";
import { FACTOR_TEXT } from "#/features/session/second-factor.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/recovery-codes")({
    head: ({ matches }) => pageHead(FACTOR_TEXT.newTitle, matches),
    component: RecoveryCodesPage,
});

const root = getRouteApi("__root__");

function RecoveryCodesPage() {
    const { name } = root.useLoaderData();
    const router = useRouter();
    const toStart = () => router.history.push("/");
    return (
        <div className="flex w-full max-w-105 flex-col gap-4">
            <NewCodes appName={name} onDone={toStart} onCancel={toStart} />
        </div>
    );
}
