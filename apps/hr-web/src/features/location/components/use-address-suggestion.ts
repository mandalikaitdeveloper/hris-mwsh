import { AppError } from "@hris/web-core/app-error";
import { useMutation } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { locationCalls, type Place } from "../location.mode";
import type { Position } from "../location.schema";
import type { PlaceAt } from "../location.server";

/** The two coordinate fields of the form. */
export type PointText = { latitude: string; longitude: string };
export const keyOf = ({ latitude, longitude }: PointText) => `${latitude},${longitude}`;

/** What the box shows. `at` is the point of the form that it belongs to. */
export type Suggestion = { at: string } & ({ found: PlaceAt } | { failed: "abroad" | "busy" | "none" });

const isAbroad = (cause: unknown) =>
    cause instanceof AppError && cause.status === 422 && cause.details.some(({ path }) => path === "point");
const isBusy = (cause: unknown) => cause instanceof AppError && cause.status === 429;

/**
 * The address of the position of the device (BR30). It is asked once for each found position and never cached. A
 * change of the point, a save, a newer press, and the end of the page make a running or a shown answer too late.
 */
export function useAddressSuggestion(place: Place, pointKey: string, saving: boolean) {
    // A POST (FS11). No `gcTime`: the position stays in no cache.
    const lookup = useMutation({
        mutationFn: (position: Position) => locationCalls(place).placeAt(position),
        gcTime: 0,
    });
    const [shown, setShown] = useState<Suggestion>();
    /** The request whose answer still counts. */
    const live = useRef<{ at: string }>(undefined);
    if (shown && (saving || shown.at !== pointKey)) setShown(undefined);
    useEffect(() => {
        if (live.current && (saving || live.current.at !== pointKey)) live.current = undefined;
    }, [pointKey, saving]);
    useEffect(
        () => () => {
            live.current = undefined;
        },
        [],
    );

    const drop = () => {
        live.current = undefined;
        setShown(undefined);
    };
    /**
     * `position` is what the device gave, and `at` the fields that the form wrote for it. A point outside Indonesia
     * goes back to `before`, by `restore`.
     */
    const ask = (position: Position, at: PointText, before: PointText, restore: () => void) => {
        drop();
        const mine = { at: keyOf(at) };
        live.current = mine;
        lookup.mutateAsync(position).then(
            (found) => {
                if (live.current === mine) setShown({ at: mine.at, found });
            },
            (cause: unknown) => {
                if (live.current !== mine) return;
                if (!isAbroad(cause)) return setShown({ at: mine.at, failed: isBusy(cause) ? "busy" : "none" });
                live.current = undefined;
                restore();
                setShown({ at: keyOf(before), failed: "abroad" });
            },
        );
    };
    return { shown, ask, drop };
}
