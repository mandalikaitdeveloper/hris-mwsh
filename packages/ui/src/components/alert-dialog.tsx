import type { LucideIcon } from "lucide-react";
import { AlertDialog as Primitive } from "radix-ui";
import { type ReactElement, type ReactNode, useRef } from "react";
import { IconTitle } from "./icon-title";
import { useReturnFocus } from "./use-return-focus";

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    title: string;
    /** Shown in a tile beside the title. */
    icon?: LucideIcon;
    description: ReactNode;
    /** The button at the left. A press closes the dialog. */
    secondary: ReactElement;
    /** The button at the right. A press closes the dialog. */
    primary: ReactElement;
    /** Set `primary` when the left button is the one that loses work, as "Keluar" does. */
    initialFocus?: "secondary" | "primary";
};

/** For a decision. A click outside does not close it (FF08, DS-M03). */
export function AlertDialog(props: Props) {
    const { open, onOpenChange, title, icon, description, secondary, primary, initialFocus = "secondary" } = props;
    const returnFocus = useReturnFocus();
    const secondaryRef = useRef<HTMLButtonElement>(null);
    const primaryRef = useRef<HTMLButtonElement>(null);
    const heading = <Primitive.Title className="text-title font-bold text-foreground">{title}</Primitive.Title>;
    return (
        <Primitive.Root open={open} onOpenChange={onOpenChange}>
            <Primitive.Portal>
                <Primitive.Overlay className="fixed inset-0 bg-foreground/50" />
                <Primitive.Content
                    onOpenAutoFocus={(event) => {
                        returnFocus.remember();
                        event.preventDefault();
                        (initialFocus === "primary" ? primaryRef : secondaryRef).current?.focus();
                    }}
                    onCloseAutoFocus={returnFocus.onCloseAutoFocus}
                    className="fixed top-1/2 left-1/2 flex w-[calc(100%-2rem)] max-w-md -translate-1/2 flex-col gap-4 rounded-lg border border-border bg-card p-6 shadow-elevated"
                >
                    {icon ? <IconTitle icon={icon}>{heading}</IconTitle> : heading}
                    <Primitive.Description className="text-body text-muted-foreground">
                        {description}
                    </Primitive.Description>
                    <div className="flex flex-wrap justify-end gap-2">
                        <Primitive.Cancel ref={secondaryRef} asChild>
                            {secondary}
                        </Primitive.Cancel>
                        <Primitive.Action ref={primaryRef} asChild>
                            {primary}
                        </Primitive.Action>
                    </div>
                </Primitive.Content>
            </Primitive.Portal>
        </Primitive.Root>
    );
}
