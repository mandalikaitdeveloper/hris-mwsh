import { X } from "lucide-react";
import { Dialog } from "radix-ui";
import type { ReactNode } from "react";
import { cn, focusRing } from "../cn";
import { useReturnFocus } from "./use-return-focus";

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    title: string;
    titleSrOnly?: boolean;
    className?: string;
    children: ReactNode;
};

/** A panel from the left, for the sidebar below `lg` (DS-L03). */
export function Sheet({ open, onOpenChange, title, titleSrOnly = false, className, children }: Props) {
    const returnFocus = useReturnFocus();
    return (
        <Dialog.Root open={open} onOpenChange={onOpenChange}>
            <Dialog.Portal>
                <Dialog.Overlay className="fixed inset-0 bg-foreground/50" />
                <Dialog.Content
                    onOpenAutoFocus={returnFocus.remember}
                    onCloseAutoFocus={returnFocus.onCloseAutoFocus}
                    aria-describedby={undefined}
                    className={cn(
                        "fixed inset-y-0 left-0 flex w-72 max-w-full flex-col overflow-y-auto bg-card shadow-elevated",
                        className,
                    )}
                >
                    <Dialog.Title className={titleSrOnly ? "sr-only" : "p-4 text-title font-bold"}>
                        {title}
                    </Dialog.Title>
                    {children}
                    {/* A screen reader on a phone has no Escape key. Last in order, so the focus starts on the content. */}
                    <Dialog.Close
                        aria-label="Tutup"
                        className={cn(
                            "absolute top-1.5 right-1.5 flex size-11 items-center justify-center rounded-md border border-transparent",
                            focusRing,
                        )}
                    >
                        <X aria-hidden className="size-4" />
                    </Dialog.Close>
                </Dialog.Content>
            </Dialog.Portal>
        </Dialog.Root>
    );
}
