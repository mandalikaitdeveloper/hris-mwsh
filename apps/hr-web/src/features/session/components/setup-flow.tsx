import { RotateCcw, WifiOff } from "lucide-react";
import { offlineIcon } from "@hris/ui/offline-icon";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { AppError, errorText, isUncertain } from "@hris/web-core/app-error";
import { useMutation } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Frame } from "#/components/layout/frame";
import { setUpFactorFn } from "../second-factor.functions";
import { FACTOR_TEXT } from "../second-factor.labels";
import { startOverFn } from "../sign-in.functions";
import { RecoveryCodes } from "./recovery-codes";
import { SetupForm } from "./setup-form";

type Props = {
    appName: string;
    needsPassword: boolean;
    onDone: () => void;
    onRestart: () => void;
    onStartOver: () => void;
};

type Factor = { secret: string; otpauth_url: string };

export function SetupFlow({ appName, needsPassword, onDone, onRestart, onStartOver }: Props) {
    // The secret and the codes live here only: in no query, mutation, or store, and they go with the page.
    const [factor, setFactor] = useState<Factor>();
    const [codes, setCodes] = useState<string[]>();
    const [failure, setFailure] = useState<unknown>();
    const [lost, setLost] = useState(false);
    const setUp = useMutation({
        mutationFn: async () => {
            try {
                const answer = await setUpFactorFn();
                if (answer.next === "restart") return onRestart();
                setFactor(answer);
            } catch (cause) {
                // A 401 here means the started sign-in is over: no code was typed yet.
                if (cause instanceof AppError && cause.status === 401) return onRestart();
                setFailure(cause);
            }
        },
    });
    // Each call replaces the secret, so a second one would make the scanned code useless.
    const asked = useRef(false);
    const ask = setUp.mutate;
    useEffect(() => {
        if (asked.current) return;
        asked.current = true;
        ask();
    }, [ask]);
    const startOver = useMutation({ mutationFn: () => startOverFn(), onSuccess: onStartOver, onError: setFailure });

    if (codes)
        return (
            <Frame title={FACTOR_TEXT.codesTitle}>
                <RecoveryCodes appName={appName} codes={codes} onDone={onDone} />
            </Frame>
        );

    const stopped = lost || (!factor && failure !== undefined);
    const startOverButton = (
        <Button
            variant={stopped ? "default" : "link"}
            className={stopped ? undefined : "self-start px-0 text-muted-foreground"}
            disabled={startOver.isPending}
            onClick={() => startOver.mutate()}
        >
            <RotateCcw aria-hidden />
            {FACTOR_TEXT.startOver}
        </Button>
    );
    return (
        <Frame title={FACTOR_TEXT.setupTitle}>
            {stopped ? (
                <>
                    <Alert icon={lost ? WifiOff : offlineIcon(failure)}>
                        {lost ? FACTOR_TEXT.lostAnswer : errorText(failure)}
                    </Alert>
                    {startOverButton}
                </>
            ) : (
                <>
                    <p className="text-body">{FACTOR_TEXT.why}</p>
                    {factor ? (
                        <SetupForm
                            factor={factor}
                            needsPassword={needsPassword}
                            onCodes={setCodes}
                            onRestart={onRestart}
                            onFailure={(cause) => {
                                const uncertain = isUncertain(cause);
                                if (uncertain) setLost(true);
                                return uncertain;
                            }}
                        />
                    ) : (
                        <Skeleton className="size-48" />
                    )}
                    {startOverButton}
                </>
            )}
        </Frame>
    );
}
