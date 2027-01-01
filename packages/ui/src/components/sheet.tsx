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
    /** `left` holds the sidebar. `right` is the panel of a record (DS-F04). */
    side?: "left" | "right";
    /** One line below the title, for example the path of the record. */
    description?: ReactNode;
    className?: string;
    children: ReactNode;
};

const SIDES = { left: "left-0 w-72", right: "right-0 w-full border-l border-border md:w-lg" };

/** A panel at a side: the sidebar below `lg` (DS-L03), and the panel of a record. */
export function Sheet(props: Props) {
    const { open, onOpenChange, title, titleSrOnly = false, side = "left", description, className, children } = props;
    const returnFocus = useReturnFocus();
    return (
        <Dialog.Root open={open} onOpenChange={onOpenChange}>
            <Dialog.Portal>
                <Dialog.Overlay className="fixed inset-0 bg-foreground/50" />
                <Dialog.Content
                    onOpenAutoFocus={returnFocus.remember}
                    onCloseAutoFocus={returnFocus.onCloseAutoFocus}
                    {...(!description && { "aria-describedby": undefined })}
                    data-side={side}
                    className={cn(
                        "fixed inset-y-0 flex max-w-full flex-col overflow-y-auto bg-card shadow-elevated",
                        SIDES[side],
                        className,
                    )}
                >
                    <Dialog.Title
                        className={
                            titleSrOnly ? "sr-only" : cn("p-4 pr-14 text-title font-bold", description && "pb-1")
                        }
                    >
                        {title}
                    </Dialog.Title>
                    {description && (
                        <Dialog.Description className="px-4 pb-4 text-help wrap-anywhere text-muted-foreground">
                            {description}
                        </Dialog.Description>
                    )}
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
