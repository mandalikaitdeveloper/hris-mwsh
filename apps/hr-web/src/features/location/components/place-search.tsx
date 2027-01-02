import { Button } from "@hris/ui/button";
import { Input } from "@hris/ui/input";
import { errorText } from "@hris/web-core/app-error";
import { useMutation } from "@tanstack/react-query";
import { LoaderCircle, MapPin, Search } from "lucide-react";
import { type FocusEvent, type KeyboardEvent, type ReactNode, useRef, useState } from "react";
import { type ChosenRegion, placesQuery, type Point } from "../location.form";
import { LOCATION_TEXT, PLACE_ERRORS } from "../location.labels";
import { locationCalls, type Place } from "../location.mode";
import { MAP_TEXT } from "../map/map.labels";

/** The API takes a search of at least 3 characters, and at most 200. */
const SHORTEST = 3;
const LONGEST = 200;
const MOST_RESULTS = 5;

/** The first result takes the keyboard, unless the person writes elsewhere by now. */
const takeFocus = (node: HTMLButtonElement | null) => {
    const search = node?.closest("[data-place-search]");
    const focused = document.activeElement;
    if (focused === document.body || search?.contains(focused)) node?.focus();
};

type Props = {
    place: Place;
    address: string;
    region: ChosenRegion | null;
    onPoint: (point: Point) => void;
    /** Stands beside the button of the search. */
    actions?: ReactNode;
    /** The map. The results lie over it. */
    children?: ReactNode;
};

/**
 * The search of an address above the map. It starts from its button or from Enter only (BR12), and a result gives the
 * point, never the address.
 */
export function PlaceSearch({ place, address, region, onPoint, actions, children }: Props) {
    // A POST and no cache: each press asks, and the text stays out of every URL (FS11).
    const search = useMutation({ mutationFn: (q: string) => locationCalls(place).places(q) });
    const [typed, setTyped] = useState("");
    const [closed, setClosed] = useState(false);
    const box = useRef<HTMLInputElement>(null);
    const panel = useRef<HTMLDivElement>(null);
    // An empty box takes the address with its district and regency.
    const query = typed.trim() || placesQuery(address, region);
    const ready = query.length >= SHORTEST && !search.isPending;
    const found = search.data?.slice(0, MOST_RESULTS);
    const open = !closed && !search.isPending && found !== undefined && found.length > 0;

    const ask = () => {
        if (!ready) return;
        setClosed(false);
        search.mutate(query);
    };
    const close = () => {
        setClosed(true);
        box.current?.focus();
    };
    const choose = (point: Point) => {
        onPoint(point);
        close();
    };
    const keys = (event: KeyboardEvent) => {
        if (!open) return;
        if (event.key === "Escape") {
            event.preventDefault();
            close();
            return;
        }
        const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
        if (!step) return;
        const results = [...(panel.current?.querySelectorAll("button") ?? [])];
        const at = results.indexOf(document.activeElement as HTMLButtonElement); // reason: -1 for another element
        event.preventDefault();
        results[Math.min(Math.max(at + step, 0), results.length - 1)]?.focus();
    };
    // A focus that goes to another part of the page closes the list. A press that moves no focus does not.
    // The test reads the DOM: the first result takes the focus before React sets the ref of the panel.
    const left = ({ relatedTarget }: FocusEvent) => {
        // Only a list that shows can close: an answer that comes later still shows.
        if (open && relatedTarget && !relatedTarget.closest("[data-place-keeps]")) setClosed(true);
    };

    return (
        <div data-place-search className="flex flex-1 flex-col gap-3">
            <div data-place-keeps className="flex flex-wrap items-center gap-2" onBlur={left}>
                <div className="flex min-w-60 flex-1 gap-2">
                    <Input
                        ref={box}
                        size="field"
                        className="min-w-0 flex-1"
                        aria-label={LOCATION_TEXT.placeBox}
                        placeholder={LOCATION_TEXT.placeBoxHint}
                        autoComplete="off"
                        enterKeyHint="search"
                        maxLength={LONGEST}
                        value={typed}
                        onChange={(event) => setTyped(event.target.value)}
                        onKeyDown={(event) => {
                            if (event.key !== "Enter") return keys(event);
                            // The box is no field of the Location: Enter searches and never saves.
                            event.preventDefault();
                            ask();
                        }}
                    />
                    <Button variant="outline" size="sm" className="min-h-9" disabled={!ready} onClick={ask}>
                        {search.isPending ? (
                            <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                        ) : (
                            <Search aria-hidden />
                        )}
                        {search.isPending ? LOCATION_TEXT.searching : LOCATION_TEXT.search}
                    </Button>
                </div>
                {actions}
                <p
                    role="status"
                    className={
                        search.isError || found?.length === 0
                            ? `order-last basis-full text-help ${search.isError ? "text-destructive" : "text-muted-foreground"}`
                            : "sr-only"
                    }
                >
                    {search.isError && errorText(search.error, PLACE_ERRORS)}
                    {found?.length === 0 && LOCATION_TEXT.noPlace}
                </p>
            </div>
            <div
                className="relative flex flex-1 flex-col"
                onPointerDownCapture={({ target }) => {
                    if (open && !panel.current?.contains(target as Node)) setClosed(true); // reason: a target is a node
                }}
            >
                {children}
                {open && (
                    // After the map in the page, so it paints over it without a z-index (DS-E03).
                    <div
                        ref={panel}
                        data-place-keeps
                        onBlur={left}
                        className="absolute inset-x-2 top-2 flex max-h-[calc(100%-1rem)] flex-col gap-1 rounded-md border border-border bg-popover p-1 shadow-elevated"
                    >
                        <ul className="flex min-h-0 flex-col overflow-y-auto p-1">
                            {found.map(({ label, latitude, longitude }, index) => (
                                <li key={`${index}-${label}`}>
                                    <Button
                                        ref={index === 0 ? takeFocus : undefined}
                                        variant="ghost"
                                        size="sm"
                                        className="h-auto min-h-9 w-full justify-start py-2 text-left font-normal whitespace-normal"
                                        onClick={() => choose({ latitude, longitude })}
                                        onKeyDown={keys}
                                    >
                                        <MapPin aria-hidden />
                                        {label}
                                    </Button>
                                </li>
                            ))}
                        </ul>
                        <p className="shrink-0 px-2 pb-1 text-help text-muted-foreground">{MAP_TEXT.credit}</p>
                    </div>
                )}
            </div>
        </div>
    );
}
