import { Button } from "@hris/ui/button";
import { TextField } from "@hris/ui/text-field";
import { MapPinOff } from "lucide-react";
import type { Control } from "react-hook-form";
import { LOCATION_TEXT } from "../location.labels";
import type { LocationFields } from "../location.schema";

type Props = {
    control: Control<LocationFields>;
    latitude: string;
    longitude: string;
    busy: boolean;
    onClear: () => void;
};

/** The way to a point without a map and without a mouse (AC14). The radius belongs to a point (BR6). */
export function LocationPointFields({ control, latitude, longitude, busy, onClear }: Props) {
    const shared = { control, readOnly: busy, autoComplete: "off", inputMode: "decimal" as const };
    return (
        <>
            <div className="grid items-start gap-3 @sm:grid-cols-3">
                <TextField {...shared} name="point.latitude" label="Latitude" />
                <TextField {...shared} name="point.longitude" label="Longitude" />
                {latitude.trim() && longitude.trim() && (
                    <TextField
                        {...shared}
                        inputMode="numeric"
                        name="point.radius_m"
                        label="Radius (meter)"
                        help={LOCATION_TEXT.radiusHelp}
                    />
                )}
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-help text-muted-foreground">{LOCATION_TEXT.pointHelp}</p>
                {(latitude.trim() || longitude.trim()) && (
                    <Button variant="outline" size="sm" className="ml-auto" disabled={busy} onClick={onClear}>
                        <MapPinOff aria-hidden />
                        Hapus Titik
                    </Button>
                )}
            </div>
        </>
    );
}
