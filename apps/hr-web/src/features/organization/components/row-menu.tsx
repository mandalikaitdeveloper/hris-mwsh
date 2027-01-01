import { Button } from "@hris/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@hris/ui/dropdown-menu";
import { Ellipsis, type LucideIcon } from "lucide-react";
import { useRef } from "react";

export type RowAction = {
    label: string;
    icon: LucideIcon;
    run: () => void;
    destructive?: boolean;
    /** The id of the text that says why the action is not possible. With it the action is disabled. */
    blockedBy?: string;
};

/**
 * The actions of one row (DS-G04). An action runs after the menu gave the focus back to its button, so a sheet or a
 * dialog that it opens returns the focus there (DS-A07).
 */
export function RowMenu({ name, actions }: { name: string; actions: RowAction[] }) {
    const chosen = useRef<() => void>(undefined);
    if (actions.length === 0) return null;
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="sm" aria-label={`Aksi ${name}`}>
                    <Ellipsis aria-hidden />
                    Aksi
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
                onCloseAutoFocus={() => {
                    const run = chosen.current;
                    chosen.current = undefined;
                    if (run) queueMicrotask(run); // Radix moves the focus directly after this handler
                }}
            >
                {actions.map(({ label, icon, run, destructive, blockedBy }, index) => (
                    <div key={label} role="none">
                        {destructive && index > 0 && <div role="separator" className="my-1 h-px bg-border" />}
                        <DropdownMenuItem
                            icon={icon}
                            disabled={blockedBy !== undefined}
                            aria-describedby={blockedBy}
                            className={destructive ? "text-destructive" : undefined}
                            onSelect={() => {
                                chosen.current = run;
                            }}
                        >
                            {label}
                        </DropdownMenuItem>
                    </div>
                ))}
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
