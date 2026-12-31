import { FormPanel, type FormOverlayProps } from "./form-sheet";

/**
 * A wide form in the middle of the page, such as the rights of a role (DS-F09): at most 1024px wide and 90dvh high. It
 * has the parts of `FormSheet`, so a `DiscardDialog` works above it the same way. Mount it to open it.
 */
export function LargeDialog(props: FormOverlayProps) {
    return (
        <FormPanel
            {...props}
            className="top-1/2 left-1/2 h-[90dvh] w-[calc(100%-2rem)] max-w-5xl -translate-1/2 overflow-hidden rounded-lg border"
        />
    );
}
