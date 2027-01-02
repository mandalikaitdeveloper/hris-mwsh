import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { useQuery } from "@tanstack/react-query";
import { RotateCcw } from "lucide-react";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import type { MapPoint } from "../geometry";
import type { createLocationMap } from "../map-engine";
import { MAP_TEXT } from "../map.labels";
import { mapQueries } from "../map.queries";

type Props = {
    /** The point of the form, or `null`. A value outside the globe shows no pin. */
    point: MapPoint | null;
    /** In meters, or `null`. */
    radius: number | null;
    /** For a person without the write right, and for an inactive Location. */
    readOnly?: boolean;
    /** A click, a drag, or an arrow key of the pin. Both numbers have at most 6 decimals. */
    onPointChange: (point: MapPoint) => void;
};

/** The map of a Location (ADR 0029). Without it, the form still works with typed coordinates (BR13). */
export function LocationMap(props: Props) {
    const style = useQuery(mapQueries.style());
    const [attempt, setAttempt] = useState(0);
    const [failed, setFailed] = useState(false);
    const styleUrl = style.data?.styleUrl;
    const down = failed || style.isError || styleUrl === null;
    const retry = () => {
        setFailed(false);
        setAttempt((count) => count + 1);
        void style.refetch();
    };

    return (
        // It takes the height that its card leaves. MapLibre follows the box with its own `ResizeObserver`.
        <div className="flex flex-1 flex-col gap-1">
            {down ? (
                <Alert>
                    {MAP_TEXT.down}
                    <Button variant="outline" size="sm" onClick={retry}>
                        <RotateCcw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            ) : styleUrl ? (
                <MapCanvas key={attempt} {...props} styleUrl={styleUrl} onFail={() => setFailed(true)} />
            ) : (
                <Skeleton className="min-h-80 w-full flex-1" />
            )}
            <p className="text-help text-muted-foreground">{MAP_TEXT.credit}</p>
        </div>
    );
}

type CanvasProps = Props & { styleUrl: string; onFail: () => void };

/** One MapLibre map, from its mount to its removal. */
function MapCanvas({ styleUrl, point, radius, readOnly = false, onPointChange, onFail }: CanvasProps) {
    const box = useRef<HTMLDivElement>(null);
    const [map, setMap] = useState<ReturnType<typeof createLocationMap>>();
    const [ready, setReady] = useState(false);
    const current = useEffectEvent(() => ({ point, radius, readOnly }));
    const report = useEffectEvent(onPointChange);
    const fail = useEffectEvent(onFail);

    useEffect(() => {
        let gone = false;
        let made: ReturnType<typeof createLocationMap> | undefined;
        import("../map-engine")
            .then((engine) => {
                if (gone || !box.current) return;
                made = engine.createLocationMap(box.current, {
                    styleUrl,
                    view: current(),
                    onPoint: (next) => report(next),
                    onReady: () => setReady(true),
                    onError: () => fail(),
                });
                setMap(made);
            })
            // The chunk did not load, or the browser cannot draw the map.
            .catch(() => {
                if (!gone) fail();
            });
        return () => {
            gone = true;
            made?.remove();
        };
    }, [styleUrl]);

    // Numbers, not the object: a form makes a new object on each render.
    const latitude = point?.latitude;
    const longitude = point?.longitude;
    useEffect(() => {
        const next = latitude === undefined || longitude === undefined ? null : { latitude, longitude };
        map?.update({ point: next, radius, readOnly });
    }, [map, latitude, longitude, radius, readOnly]);

    return (
        // `contain-paint`: the attribution is HTML of the style host, and a `fixed` child must stay in this box.
        <div className="relative isolate min-h-80 flex-1 overflow-hidden rounded-md border border-border contain-paint">
            {/* A box of its own: the class of MapLibre sets `position` on the element that holds the map. */}
            <div className="absolute inset-0">
                <div ref={box} className="size-full" />
            </div>
            {!ready && <Skeleton className="absolute inset-0" />}
        </div>
    );
}
