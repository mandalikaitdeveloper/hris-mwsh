import { type RefObject, useEffect } from "react";

/** The way of the pointer that makes a press a drag. */
const START = 6;
const CONTROLS = "a, button, input, select, textarea, label, [role=button], [role=checkbox]";

/**
 * More ways to scroll the columns sideways: a drag of the cells that scroll (`data-scrolls`) with the mouse, and the wheel
 * above the bar. The frame holds the scroll box and the bar. The browser itself does the wheel above the box.
 */
export function useSideScroll(table: RefObject<HTMLTableElement | null>, active: boolean) {
    useEffect(() => {
        const box = table.current?.parentElement;
        const frame = box?.parentElement;
        if (!box || !frame || !active) return;
        const stop = new AbortController();
        const { signal } = stop;

        const wheel = (event: WheelEvent) => {
            if (event.ctrlKey || (event.target instanceof Node && box.contains(event.target))) return;
            const sideways = Math.abs(event.deltaX) >= Math.abs(event.deltaY);
            if (!sideways && !event.shiftKey) return; // the page scrolls
            event.preventDefault();
            const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
            box.scrollBy({ left: (sideways ? event.deltaX : event.deltaY) * unit });
        };

        let drag: { id: number; x: number; y: number; left: number; active: boolean } | undefined;
        const press = (event: PointerEvent) => {
            const { target, pointerId, clientX, clientY } = event;
            if (event.pointerType !== "mouse" || event.button !== 0 || !(target instanceof Element)) return;
            if (!target.closest("[data-scrolls]") || target.closest(CONTROLS)) return;
            drag = { id: pointerId, x: clientX, y: clientY, left: box.scrollLeft, active: false };
        };
        const pull = (event: PointerEvent) => {
            if (!drag || drag.id !== event.pointerId) return;
            const way = event.clientX - drag.x;
            if (!drag.active) {
                const down = Math.abs(event.clientY - drag.y);
                if (down >= START && down > Math.abs(way)) return end(); // a selection of text across rows
                if (Math.abs(way) < START) return;
                drag.active = true;
                box.setPointerCapture(event.pointerId);
                box.dataset.panning = "";
                window.getSelection()?.removeAllRanges();
            }
            box.scrollTo({ left: drag.left - way });
        };
        const end = () => {
            drag = undefined;
            delete box.dataset.panning;
        };

        frame.addEventListener("wheel", wheel, { passive: false, signal });
        box.addEventListener("pointerdown", press, { signal });
        box.addEventListener("pointermove", pull, { signal });
        box.addEventListener("lostpointercapture", end, { signal });
        for (const name of ["pointerup", "pointercancel", "blur"]) window.addEventListener(name, end, { signal });
        return () => {
            end();
            stop.abort();
        };
    }, [table, active]);
}
