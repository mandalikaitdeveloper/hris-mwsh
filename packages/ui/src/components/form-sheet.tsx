import type { LucideIcon } from "lucide-react";
import { Dialog } from "radix-ui";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "../cn";
import { IconTitle } from "./icon-title";
import { useReturnFocus } from "./use-return-focus";

export type FormOverlayProps = {
    title: string;
    /** Shown in a tile beside the title (DS-N06). */
    icon: LucideIcon;
    /** One line below the title. */
    description?: ReactNode;
    /** The request runs: Escape and a click outside do nothing. */
    busy: boolean;
    /** Escape, or a click outside a sheet. The caller asks first when the form has changes (DS-O05). */
    onClose: () => void;
    onSubmit: ComponentProps<"form">["onSubmit"];
    /** The message of a failed save and the `SubmitButton`. It stays in view. */
    footer: ReactNode;
    children: ReactNode;
};

/** Create or edit from the right (DS-F04). Mount it to open it, so the form in it starts with fresh values. */
export function FormSheet(props: FormOverlayProps) {
    return <FormPanel {...props} className="inset-y-0 right-0 w-full border-l md:w-lg" />;
}

/**
 * The dialog of a form: the header with its icon, a body that scrolls, and a footer that stays. `className` gives the place
 * and the size. `FormSheet` and `LargeDialog` are its two shapes.
 *
 * A window at most 640px high and below 768px wide, such as a zoom of 200%, has no room for fixed parts. There the three
 * scroll as one, so nothing is squeezed and no fixed part can hide the focus (WCAG 1.4.10, 2.4.11).
 */
export function FormPanel(props: FormOverlayProps & { className: string }) {
    const { title, icon, description, busy, onClose, onSubmit, footer, children, className } = props;
    const returnFocus = useReturnFocus();
    return (
        <Dialog.Root open onOpenChange={(open) => !open && !busy && onClose()}>
            <Dialog.Portal>
                <Dialog.Overlay className="fixed inset-0 bg-foreground/50" />
                <Dialog.Content
                    onOpenAutoFocus={returnFocus.remember}
                    onCloseAutoFocus={returnFocus.onCloseAutoFocus}
                    {...(!description && { "aria-describedby": undefined })}
                    className={cn(
                        "fixed flex flex-col border-border bg-card shadow-elevated",
                        className,
                        "max-md:[@media(max-height:40rem)]:overflow-y-auto",
                    )}
                >
                    <header className="shrink-0 border-b border-border p-4 md:px-6">
                        <IconTitle icon={icon}>
                            <Dialog.Title className="text-title font-bold text-foreground">{title}</Dialog.Title>
                            {description && (
                                <Dialog.Description className="text-help text-muted-foreground">
                                    {description}
                                </Dialog.Description>
                            )}
                        </IconTitle>
                    </header>
                    {/* `post`: a submit before the hydration must not write the values into the address. */}
                    <form
                        noValidate
                        method="post"
                        onSubmit={onSubmit}
                        className="flex min-h-0 flex-1 flex-col max-md:[@media(max-height:40rem)]:flex-none"
                    >
                        <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4 md:px-6 max-md:[@media(max-height:40rem)]:flex-none max-md:[@media(max-height:40rem)]:overflow-visible">
                            {children}
                        </div>
                        <footer className="flex shrink-0 flex-col gap-4 border-t border-border p-4 md:px-6">
                            {footer}
                        </footer>
                    </form>
                </Dialog.Content>
            </Dialog.Portal>
        </Dialog.Root>
    );
}
