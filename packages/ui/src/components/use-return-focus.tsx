import { useRef } from "react";

/**
 * Radix returns the focus to its own trigger. These overlays open from state and have none, so the focus would fall to the
 * page (DS-A07). An opener that is gone, such as a deleted row, needs a place from its caller.
 */
export function useReturnFocus() {
    const opener = useRef<Element | null>(null);
    return {
        remember: () => {
            opener.current = document.activeElement;
        },
        onCloseAutoFocus: (event: Event) => {
            event.preventDefault();
            if (opener.current instanceof HTMLElement) opener.current.focus();
        },
    };
}
