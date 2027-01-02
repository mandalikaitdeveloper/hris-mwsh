import { Button } from "@hris/ui/button";
import { formatNumber } from "@hris/web-core/format";
import { LoaderCircle, LocateFixed } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { Point } from "../location.form";
import { LOCATION_TEXT } from "../location.labels";

/** One read of the position: exact, with a time limit, and never a kept one (BR29). */
const OPTIONS: PositionOptions = { enableHighAccuracy: true, timeout: 10_000, maximumAge: 0 };
/** In meters. Above it the pin is likely wrong, so the text asks the person to move it. */
const ROUGH_ABOVE = 200;

const TONES = {
    info: "border-info/25 bg-info/10",
    warning: "border-warning/25 bg-warning/10",
    destructive: "border-destructive/25 bg-destructive/10",
} as const;
/** `at` is the point that the text belongs to. After another change of the point it does not show. */
type Outcome = { tone: keyof typeof TONES; text: string; at: string };

type Props = {
    /** The two coordinate fields of the form, joined by a comma. */
    pointKey: string;
    /** A save runs, so no position may change the form. */
    saving: boolean;
    /** A new press: what an older position gave is too late. */
    onPress?: () => void;
    onPoint: (point: Point) => void;
};

/** "Lokasi Saat Ini": the position of the device, read once after a press. Nothing follows the device. */
export function CurrentPosition({ pointKey, saving, onPress, onPoint }: Props) {
    /** The number of the newest request. An answer with an older number is too late. */
    const newest = useRef(0);
    const [pending, setPending] = useState<string>();
    const [outcome, setOutcome] = useState<Outcome>();
    if (pending !== undefined && (pending !== pointKey || saving)) setPending(undefined);
    // Another change of the point, a save, and the end of the page make the running request too late.
    useEffect(
        () => () => {
            newest.current += 1;
        },
        [pointKey, saving],
    );

    const locate = () => {
        const mine = ++newest.current;
        setOutcome(undefined);
        onPress?.();
        const missing = { tone: "destructive", text: LOCATION_TEXT.positionMissing, at: pointKey } as const;
        // A page without HTTPS, or an old browser, has no service.
        if (!navigator.geolocation) return setOutcome(missing);
        setPending(pointKey);
        navigator.geolocation.getCurrentPosition(
            ({ coords: { latitude, longitude, accuracy } }) => {
                if (mine !== newest.current) return;
                setPending(undefined);
                const meters = formatNumber(Math.round(accuracy));
                const rough = accuracy > ROUGH_ABOVE;
                setOutcome({
                    tone: rough ? "warning" : "info",
                    text: rough ? LOCATION_TEXT.positionRough(meters) : LOCATION_TEXT.positionFound(meters),
                    at: `${latitude.toFixed(6)},${longitude.toFixed(6)}`,
                });
                onPoint({ latitude, longitude });
            },
            ({ code }) => {
                if (mine !== newest.current) return;
                setPending(undefined);
                // 1 is "permission denied". No position (2) and the time limit (3) share one text.
                const refused = { ...missing, text: LOCATION_TEXT.positionRefused };
                setOutcome(code === 1 ? refused : missing);
            },
            OPTIONS,
        );
    };

    const busy = pending !== undefined;
    const shown = !busy && outcome?.at === pointKey ? outcome : undefined;
    return (
        <>
            {/* It stays active while it searches: a new press replaces the older request. */}
            <Button variant="outline" size="sm" className="min-h-9" disabled={saving} onClick={locate}>
                {busy ? <LoaderCircle aria-hidden className="motion-safe:animate-spin" /> : <LocateFixed aria-hidden />}
                {busy ? LOCATION_TEXT.locating : LOCATION_TEXT.currentPosition}
            </Button>
            {/* The region stays in the page, so a screen reader hears each new text. */}
            <p
                role="status"
                className={
                    shown ? `order-last basis-full rounded-md border p-3 text-help ${TONES[shown.tone]}` : "sr-only"
                }
            >
                {shown?.text}
            </p>
        </>
    );
}
