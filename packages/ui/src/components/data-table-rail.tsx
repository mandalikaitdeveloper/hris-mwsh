import { ChevronLeft, ChevronRight } from "lucide-react";
import { type KeyboardEvent, type PointerEvent, type RefObject, useEffect, useState } from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import type { Pins } from "./table-columns-pins";

const STEP = 160;

type Props = { table: RefObject<HTMLTableElement | null>; tableId: string; center: Pins["center"] };

/**
 * The bar below the columns that scroll, inside the frame of the table. It shows that more columns exist, also where the
 * browser hides its own bar.
 */
export function ScrollRail({ table, tableId, center }: Props) {
    const { left, right, width, overflow, bar } = center;
    const [offset, setOffset] = useState(0);
    useEffect(() => {
        const box = table.current?.parentElement;
        if (!box) return;
        const follow = () => setOffset(box.scrollLeft);
        follow();
        box.addEventListener("scroll", follow);
        return () => box.removeEventListener("scroll", follow);
    }, [table, overflow]);
    if (overflow === 0) return null;

    const at = Math.min(offset, overflow);
    const thumb = Math.min(0.9, Math.max(0.1, width / (width + overflow)));
    const scrollTo = (to: number) =>
        table.current?.parentElement?.scrollTo({ left: Math.max(0, Math.min(overflow, to)) });
    const seek = (event: PointerEvent<HTMLDivElement>) => {
        const track = event.currentTarget.getBoundingClientRect();
        scrollTo((((event.clientX - track.left) / track.width - thumb / 2) * overflow) / (1 - thumb));
    };
    const press = (event: KeyboardEvent) => {
        const to = {
            Home: 0,
            End: overflow,
            ArrowLeft: at - STEP / 2,
            ArrowRight: at + STEP / 2,
            PageUp: at - width,
            PageDown: at + width,
        }[event.key];
        if (to === undefined) return;
        event.preventDefault();
        scrollTo(to);
    };
    const arrow = { variant: "ghost", size: "icon", className: "size-7" } as const;
    return (
        <div data-rail className="flex items-center gap-1 px-2" style={{ marginLeft: left, marginRight: right + bar }}>
            <Button {...arrow} aria-label="Gulir ke kiri" onClick={() => scrollTo(at - STEP)}>
                <ChevronLeft aria-hidden />
            </Button>
            <div
                role="scrollbar"
                tabIndex={0}
                aria-label="Gulir kolom"
                aria-controls={tableId}
                aria-orientation="horizontal"
                aria-valuemin={0}
                aria-valuemax={overflow}
                aria-valuenow={Math.round(at)}
                className={cn(
                    "flex h-7 flex-1 cursor-pointer touch-none items-center rounded-md border border-transparent",
                    focusRing,
                )}
                onKeyDown={press}
                onPointerDown={(event) => {
                    event.currentTarget.setPointerCapture(event.pointerId);
                    seek(event);
                }}
                onPointerMove={(event) => event.currentTarget.hasPointerCapture(event.pointerId) && seek(event)}
            >
                <div className="h-1.5 w-full rounded-full bg-border">
                    <div
                        className="h-full rounded-full bg-primary"
                        style={{ width: `${100 * thumb}%`, marginLeft: `${(100 * (1 - thumb) * at) / overflow}%` }}
                    />
                </div>
            </div>
            <Button {...arrow} aria-label="Gulir ke kanan" onClick={() => scrollTo(at + STEP)}>
                <ChevronRight aria-hidden />
            </Button>
        </div>
    );
}
