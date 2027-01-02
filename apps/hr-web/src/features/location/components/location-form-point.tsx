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
        <div className="flex flex-col gap-2">
            <p className="text-help text-muted-foreground">{LOCATION_TEXT.pointHelp}</p>
            <div className="grid gap-4 sm:grid-cols-2">
                <TextField {...shared} name="point.latitude" label="Latitude" />
                <TextField {...shared} name="point.longitude" label="Longitude" />
            </div>
            {(latitude.trim() || longitude.trim()) && (
                <Button variant="outline" size="sm" className="self-start" disabled={busy} onClick={onClear}>
                    <MapPinOff aria-hidden />
                    Hapus Titik
                </Button>
            )}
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
    );
}
