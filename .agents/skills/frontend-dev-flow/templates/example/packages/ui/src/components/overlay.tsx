import { AlertDialog as AlertDialogPrimitive, Dialog } from "radix-ui";
import type { ReactNode } from "react";

type Props = { open: boolean; onOpenChange: (open: boolean) => void; title: string; children: ReactNode };

/** The form in it mounts with the sheet, so each opening starts with fresh values (DS-F04). */
export function Sheet({ open, onOpenChange, title, children }: Props) {
    return (
        <Dialog.Root open={open} onOpenChange={onOpenChange}>
            <Dialog.Portal>
                <Dialog.Overlay className="fixed inset-0 bg-foreground/50" />
                <Dialog.Content
                    aria-describedby={undefined}
                    className="fixed inset-y-0 right-0 flex w-full max-w-md flex-col gap-4 overflow-y-auto border-l border-border bg-card p-6 shadow-elevated"
                >
                    <Dialog.Title className="text-base font-bold">{title}</Dialog.Title>
                    {children}
                </Dialog.Content>
            </Dialog.Portal>
        </Dialog.Root>
    );
}

/** For an action that destroys data or ends access. A click outside does not close it (FF08). */
export function AlertDialog({ open, onOpenChange, title, children }: Props) {
    return (
        <AlertDialogPrimitive.Root open={open} onOpenChange={onOpenChange}>
            <AlertDialogPrimitive.Portal>
                <AlertDialogPrimitive.Overlay className="fixed inset-0 bg-foreground/50" />
                <AlertDialogPrimitive.Content
                    aria-describedby={undefined}
                    className="fixed top-1/2 left-1/2 flex w-[calc(100%-2rem)] max-w-md -translate-1/2 flex-col gap-4 rounded-md border border-border bg-card p-6 shadow-elevated"
                >
                    <AlertDialogPrimitive.Title className="text-base font-bold">{title}</AlertDialogPrimitive.Title>
                    {children}
                </AlertDialogPrimitive.Content>
            </AlertDialogPrimitive.Portal>
        </AlertDialogPrimitive.Root>
    );
}
