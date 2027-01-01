import { KeyRound, LogOut } from "lucide-react";
import { Button } from "@hris/ui/button";
import { cn } from "@hris/ui/cn";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@hris/ui/dropdown-menu";
import { Link } from "@tanstack/react-router";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { initials } from "#/lib/initials";

type Props = {
    name: string;
    username: string;
    onSignOut: () => void;
    signingOut: boolean;
    /** Only the initials show; the name stays for a screen reader. The full form stands on the dark sidebar. */
    compact?: boolean;
    className?: string;
};

export function AccountMenu({ name, username, onSignOut, signingOut, compact = false, className }: Props) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" className={cn("min-w-0 justify-start px-2 text-left", className)}>
                    <span
                        aria-hidden
                        className="grid size-8 shrink-0 place-items-center rounded-full bg-secondary text-xs font-bold text-secondary-foreground"
                    >
                        {initials(name)}
                    </span>
                    {compact ? (
                        <span className="sr-only">{name}</span>
                    ) : (
                        <span className="flex min-w-0 flex-col">
                            <span className="truncate">{name}</span>
                            {username && (
                                <span className="truncate text-help font-normal text-sidebar-muted uppercase">
                                    {username}
                                </span>
                            )}
                        </span>
                    )}
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent>
                <div className="flex flex-col px-3 py-2">
                    <span className="text-body font-bold">{name}</span>
                    <span className="text-help text-muted-foreground">{username.toUpperCase()}</span>
                </div>
                <DropdownMenuItem asChild icon={KeyRound}>
                    <Link to="/recovery-codes">{SHELL_TEXT.recoveryCodes}</Link>
                </DropdownMenuItem>
                <DropdownMenuItem icon={LogOut} onSelect={onSignOut} disabled={signingOut}>
                    {SHELL_TEXT.signOut}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
