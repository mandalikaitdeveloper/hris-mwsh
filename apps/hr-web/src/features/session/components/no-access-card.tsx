import { LogOut, ShieldX } from "lucide-react";
import { IconTitle } from "@hris/ui/icon-title";
import { Button } from "@hris/ui/button";
import { CardPage } from "#/components/layout/card-page";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

type Props = { onSignOut: () => void; signingOut: boolean };

/** An Account whose roles are all gone. It has no shell: there is no context to show (BR34). */
export function NoAccessCard({ onSignOut, signingOut }: Props) {
    return (
        <CardPage>
            <IconTitle icon={ShieldX}>
                <h1 className="text-2xl font-bold tracking-tight">{START_TEXT.noAccessTitle}</h1>
            </IconTitle>
            <p className="text-body text-muted-foreground">{START_TEXT.noAccessHint}</p>
            <Button variant="outline" onClick={onSignOut} disabled={signingOut}>
                <LogOut aria-hidden />
                {SHELL_TEXT.signOut}
            </Button>
        </CardPage>
    );
}
