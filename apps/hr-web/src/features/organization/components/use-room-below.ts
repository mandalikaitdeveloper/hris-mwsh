import { type RefObject, useLayoutEffect } from "react";

const px = (value: string) => Number.parseFloat(value) || 0;

/** The height between the top of the element and the end of the window, less the space that its ancestors add below. */
function roomFor(element: HTMLElement) {
    let room = window.innerHeight - element.getBoundingClientRect().top;
    for (let parent = element.parentElement; parent; parent = parent.parentElement) {
        const style = getComputedStyle(parent);
        // A scroll moves the element up: the room is the one of the unscrolled page.
        room -= parent.scrollTop + px(style.paddingBottom) + px(style.borderBottomWidth) + px(style.marginBottom);
    }
    return Math.floor(room);
}

/**
 * Writes that height into `--room-below`, so the element can end with the window. It is read again when the window or
 * the content of the page changes its size.
 */
export function useRoomBelow(ref: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const element = ref.current;
        if (!element) return;
        const measure = () => element.style.setProperty("--room-below", `${roomFor(element)}px`);
        measure();
        window.addEventListener("resize", measure);
        const watch = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(measure);
        watch?.observe(element.closest("main")?.firstElementChild ?? document.body);
        return () => {
            window.removeEventListener("resize", measure);
            watch?.disconnect();
        };
    }, [ref]);
}
