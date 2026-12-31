import { useEffect, useRef, useState } from "react";

/**
 * A deleted row takes the button that opened its dialog with it, so the focus would fall to the page. It goes to the title
 * once the row is gone (DS-A07). `ids` are the rows that show.
 */
export function useDeletedFocus(ids: ReadonlySet<string>) {
    const titleRef = useRef<HTMLHeadingElement>(null);
    const [deleted, setDeleted] = useState<string>();
    const gone = deleted !== undefined && !ids.has(deleted);
    useEffect(() => {
        if (gone) titleRef.current?.focus();
    }, [gone]);
    return { titleRef, onDeleted: setDeleted };
}
