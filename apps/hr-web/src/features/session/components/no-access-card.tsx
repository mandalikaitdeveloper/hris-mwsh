import { LogOut } from "lucide-react";
import { Button } from "@hris/ui/button";
import { Frame } from "#/components/layout/frame";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

type Props = { onSignOut: () => void; signingOut: boolean };

/** An Account whose roles are all gone. It has no shell: there is no context to show (BR34). */
export function NoAccessCard({ onSignOut, signingOut }: Props) {
    return (
        <Frame title={START_TEXT.noAccessTitle}>
            <p className="text-body text-muted-foreground">{START_TEXT.noAccessHint}</p>
            <Button variant="outline" size="lg" className="self-start" onClick={onSignOut} disabled={signingOut}>
                <LogOut aria-hidden />
                {SHELL_TEXT.signOut}
            </Button>
        </Frame>
    );
}
