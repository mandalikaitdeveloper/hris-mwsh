import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { Maximize, Minus, Plus, RotateCcw } from "lucide-react";
import { type KeyboardEvent, type PointerEvent, type ReactNode, useRef, useState } from "react";
import { CHART_TEXT } from "../chart.labels";
import { fitZoom, stepZoom, ZOOM } from "../organization.chart";
import { useRoomBelow } from "./use-room-below";

const STEP = 40;
const ARROWS: Record<string, [number, number]> = {
    ArrowLeft: [-STEP, 0],
    ArrowRight: [STEP, 0],
    ArrowUp: [0, -STEP],
    ArrowDown: [0, STEP],
};
type Drag = { x: number; y: number; left: number; top: number };

/**
 * The scroll region of the chart with its zoom (L6, L7). The arrow keys scroll it, the zoom has buttons, and a drag of
 * the background is one more way, never the only one.
 */
export function ChartFrame({ children }: { children: ReactNode }) {
    const [zoom, setZoom] = useState<number>(ZOOM.full);
    const content = useRef<HTMLDivElement>(null);
    const region = useRef<HTMLDivElement>(null);
    const drag = useRef<Drag>(undefined);
    useRoomBelow(region);

    const fit = () => {
        const view = region.current;
        const box = content.current?.getBoundingClientRect();
        if (!view || !box) return;
        const size = { width: (box.width * 100) / zoom, height: (box.height * 100) / zoom };
        setZoom(fitZoom({ width: view.clientWidth, height: view.clientHeight }, size));
    };
    const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        const step = ARROWS[event.key];
        if (!step || event.target !== event.currentTarget) return;
        event.preventDefault();
        event.currentTarget.scrollLeft += step[0];
        event.currentTarget.scrollTop += step[1];
    };
    const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
        if (event.button !== 0 || (event.target as Element).closest("button, a")) return; // reason: a DOM target
        const { scrollLeft: left, scrollTop: top } = event.currentTarget;
        drag.current = { x: event.clientX, y: event.clientY, left, top };
        event.currentTarget.setPointerCapture?.(event.pointerId);
    };
    const onPointerMove = (event: PointerEvent<HTMLDivElement>) => {
        const from = drag.current;
        if (!from) return;
        event.currentTarget.scrollLeft = from.left + from.x - event.clientX;
        event.currentTarget.scrollTop = from.top + from.y - event.clientY;
    };
    const drop = () => {
        drag.current = undefined;
    };
    return (
        <div className="flex min-w-0 flex-col gap-2">
            <div className="flex flex-wrap items-center justify-end gap-2">
                <Button
                    variant="outline"
                    size="icon"
                    aria-label={CHART_TEXT.zoomOut}
                    disabled={zoom <= ZOOM.min}
                    onClick={() => setZoom(stepZoom(zoom, -1))}
                >
                    <Minus aria-hidden />
                </Button>
                <output className="min-w-12 text-center text-body font-semibold">{`${zoom}%`}</output>
                <Button
                    variant="outline"
                    size="icon"
                    aria-label={CHART_TEXT.zoomIn}
                    disabled={zoom >= ZOOM.max}
                    onClick={() => setZoom(stepZoom(zoom, 1))}
                >
                    <Plus aria-hidden />
                </Button>
                <Button variant="outline" size="sm" onClick={fit}>
                    <Maximize aria-hidden />
                    {CHART_TEXT.fit}
                </Button>
                <Button variant="outline" size="sm" onClick={() => setZoom(ZOOM.full)}>
                    <RotateCcw aria-hidden />
                    {CHART_TEXT.reset}
                </Button>
            </div>
            {/* eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- reason: the keys and the drag scroll the box; the zoom has buttons */}
            <div
                ref={region}
                role="region"
                aria-label={CHART_TEXT.region}
                // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- reason: a scroll box needs the keyboard
                tabIndex={0}
                onKeyDown={onKeyDown}
                onPointerDown={onPointerDown}
                onPointerMove={onPointerMove}
                onPointerUp={drop}
                onPointerCancel={drop}
                className={cn(
                    // The rest of the window, and at least 420px: only a low window scrolls the page.
                    "h-[max(26.25rem,var(--room-below,70dvh))] cursor-grab overflow-auto rounded-md border border-border bg-background p-4",
                    focusRing,
                )}
            >
                <div
                    ref={content}
                    className="mx-auto w-max"
                    style={zoom === ZOOM.full ? undefined : { zoom: zoom / 100 }}
                >
                    {children}
                </div>
            </div>
        </div>
    );
}
