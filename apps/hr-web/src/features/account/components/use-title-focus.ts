import { useEffect, useRef, useState } from "react";

/**
 * A closing dialog gives the focus back to the control that opened it. That control can go away with the answer, and then
 * the focus falls to the page. `focusTitle` puts it on the title, unless something else took it (DS-A07).
 */
export function useTitleFocus() {
    const titleRef = useRef<HTMLHeadingElement>(null);
    const [asked, setAsked] = useState(0);
    useEffect(() => {
        if (asked === 0) return;
        // The dialog gives the focus back in a timer that it set just before this one.
        const timer = setTimeout(() => {
            if (document.activeElement === document.body) titleRef.current?.focus();
        });
        return () => clearTimeout(timer);
    }, [asked]);
    return { titleRef, focusTitle: () => setAsked((times) => times + 1) };
}
