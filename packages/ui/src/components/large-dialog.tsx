import { cn } from "../cn";
import { FormPanel, type FormOverlayProps } from "./form-sheet";

/**
 * A wide form in the middle of the page, such as the rights of a role (DS-F09): at most 1024px wide and 90dvh high. It
 * has the parts of `FormSheet`, so a `DiscardDialog` works above it the same way. Mount it to open it. A window of
 * at most 640px height has less padding, so the body keeps its room.
 */
export function LargeDialog(props: FormOverlayProps) {
    return (
        <FormPanel
            {...props}
            className={cn(
                "top-1/2 left-1/2 h-[90dvh] w-[calc(100%-2rem)] max-w-5xl -translate-1/2 overflow-hidden rounded-lg border",
                "[@media(max-height:40rem)]:[&>form>div]:py-2 [@media(max-height:40rem)]:[&>form>footer]:py-2 [@media(max-height:40rem)]:[&>header]:py-2",
            )}
        />
    );
}
