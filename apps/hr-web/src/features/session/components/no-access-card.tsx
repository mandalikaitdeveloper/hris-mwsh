import { Button } from "@hris/ui/button";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

type Props = { onSignOut: () => void; signingOut: boolean };

/** An Account whose roles are all gone. It has no shell: there is no context to show (BR34). */
export function NoAccessCard({ onSignOut, signingOut }: Props) {
    return (
        <main className="grid min-h-dvh place-items-center p-4">
            <div className="flex w-full max-w-md flex-col gap-4 rounded-md border border-border bg-card p-6">
                <h1 className="text-2xl font-bold tracking-tight">{START_TEXT.noAccessTitle}</h1>
                <p className="text-sm text-muted-foreground">{START_TEXT.noAccessHint}</p>
                <Button variant="outline" onClick={onSignOut} disabled={signingOut}>
                    {SHELL_TEXT.signOut}
                </Button>
            </div>
        </main>
    );
}
