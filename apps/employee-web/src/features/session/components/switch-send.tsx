import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { IconTitle } from "@hris/ui/icon-title";
import { AppError, errorText } from "@hris/web-core/app-error";
import { CircleAlert, House, ShieldX, WifiOff } from "lucide-react";
import { UI_TEXT } from "@hris/web-core/messages";
import { readSwitchState } from "@hris/web-core/switch-fragment";
import { useState } from "react";
import { SignInCard } from "#/components/layout/sign-in-card";
import { sendSwitchFn } from "#/features/session/switch.functions";
import { SwitchWait } from "./switch-card";
import { takeFragment, useRunOnce } from "./switch-once";

/**
 * Step 2 of the change (ADR 0023). It calls the server function without the query cache: a cache would keep the key,
 * and its end-of-session handler would bring the person back to this page after the sign-in.
 */
export function SwitchSend() {
    const [failure, setFailure] = useState<{ cause: unknown }>();

    useRunOnce(async () => {
        const state = readSwitchState(takeFragment());
        // Without a state there is nothing to send.
        if (!state) return window.location.replace("/");
        try {
            const { address } = await sendSwitchFn({ data: { state } });
            window.location.replace(address);
        } catch (cause) {
            if (cause instanceof AppError && cause.status === 401) return window.location.replace("/login");
            setFailure({ cause });
        }
    });

    if (!failure) return <SwitchWait />;
    const refused = failure.cause instanceof AppError && failure.cause.status === 403;
    return (
        <SignInCard>
            <IconTitle icon={refused ? ShieldX : CircleAlert}>
                <h1 className="text-2xl font-bold tracking-tight">
                    {refused ? UI_TEXT.pageRefused : UI_TEXT.pageFailed}
                </h1>
            </IconTitle>
            <Alert
                icon={failure.cause instanceof AppError && failure.cause.code === "no_connection" ? WifiOff : undefined}
            >
                {errorText(failure.cause)}
            </Alert>
            <Button asChild variant="outline" size="lg">
                <a href="/">
                    <House aria-hidden />
                    Ke Beranda
                </a>
            </Button>
        </SignInCard>
    );
}
