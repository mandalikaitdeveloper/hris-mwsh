import { Clock, LogIn, LogOut, X } from "lucide-react";
import { AlertDialog } from "@hris/ui/alert-dialog";
import { Button } from "@hris/ui/button";
import type { SessionEnd } from "@hris/web-core/session-end";
import { useState } from "react";
import { SHELL_TEXT, WARNING_TEXT } from "#/features/session/current-session.labels";

type Props = {
    end: SessionEnd;
    /** The fixed end that the warning is about: "Tutup" holds for this one only. */
    fixedEnd: string | null;
    onStay: () => void;
    onSignOut: () => void;
};

/** 2 minutes before the end (BR37, ADR 0019). The fixed end of 12 hours cannot move, so it offers no way to stay. */
export function SessionWarning({ end, fixedEnd, onStay, onSignOut }: Props) {
    const [closed, setClosed] = useState<string | null>(null);
    const fixed = end.state === "warn-fixed";
    const open = end.state === "warn-idle" || (fixed && closed !== fixedEnd);
    return (
        <AlertDialog
            open={open}
            // Escape and "Tutup" close the fixed warning. The idle one needs a choice.
            onOpenChange={(next) => {
                if (!next && fixed) setClosed(fixedEnd);
            }}
            title={WARNING_TEXT.title(end.minutes)}
            icon={Clock}
            description={fixed ? WARNING_TEXT.fixed : WARNING_TEXT.idle}
            initialFocus="primary"
            secondary={
                <Button variant="outline" onClick={onSignOut}>
                    <LogOut aria-hidden />
                    {SHELL_TEXT.signOut}
                </Button>
            }
            primary={
                fixed ? (
                    <Button>
                        <X aria-hidden />
                        {WARNING_TEXT.close}
                    </Button>
                ) : (
                    <Button onClick={onStay}>
                        <LogIn aria-hidden />
                        {WARNING_TEXT.stay}
                    </Button>
                )
            }
        />
    );
}
