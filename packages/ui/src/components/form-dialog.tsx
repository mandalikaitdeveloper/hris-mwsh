import { AlertDialog as Primitive } from "radix-ui";
import { useRef } from "react";
import type { FormOverlayProps } from "./form-sheet";
import { IconTitle } from "./icon-title";
import { useReturnFocus } from "./use-return-focus";

/**
 * A decision that needs one short input, such as a reason (DS-O06). A click outside does not close it, and neither does
 * its submit: the caller closes it after the answer. Mount it to open it. `AlertDialog` is the one without an input.
 */
export function FormDialog(props: FormOverlayProps) {
    const { title, icon, description, busy, onClose, onSubmit, footer, children } = props;
    const returnFocus = useReturnFocus();
    const form = useRef<HTMLFormElement>(null);
    return (
        <Primitive.Root open onOpenChange={(open) => !open && !busy && onClose()}>
            <Primitive.Portal>
                <Primitive.Overlay className="fixed inset-0 bg-foreground/50" />
                <Primitive.Content
                    onOpenAutoFocus={(event) => {
                        returnFocus.remember();
                        // Radix looks for its own Cancel part, which this dialog does not have.
                        event.preventDefault();
                        form.current?.querySelector<HTMLElement>("input, textarea, button")?.focus();
                    }}
                    onCloseAutoFocus={returnFocus.onCloseAutoFocus}
                    {...(!description && { "aria-describedby": undefined })}
                    className="fixed top-1/2 left-1/2 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-md -translate-1/2 flex-col gap-4 rounded-lg border border-border bg-card p-6 shadow-elevated"
                >
                    <IconTitle icon={icon}>
                        <Primitive.Title className="text-title font-bold text-foreground">{title}</Primitive.Title>
                    </IconTitle>
                    <form
                        ref={form}
                        noValidate
                        method="post"
                        onSubmit={onSubmit}
                        className="flex min-h-0 flex-1 flex-col gap-4"
                    >
                        {/* The padding keeps the focus ring of a field inside the scroll box. */}
                        <div className="-m-1 flex min-h-0 flex-col gap-4 overflow-y-auto p-1">
                            {description && (
                                <Primitive.Description className="text-body text-muted-foreground">
                                    {description}
                                </Primitive.Description>
                            )}
                            {children}
                        </div>
                        <footer className="flex shrink-0 flex-col gap-4">{footer}</footer>
                    </form>
                </Primitive.Content>
            </Primitive.Portal>
        </Primitive.Root>
    );
}
