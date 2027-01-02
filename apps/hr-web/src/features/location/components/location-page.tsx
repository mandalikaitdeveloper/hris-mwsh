import { Button } from "@hris/ui/button";
import { AppError } from "@hris/web-core/app-error";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { useRights } from "#/components/layout/use-rights";
import { contextOf, locationLink, locationsLink, type Place } from "../location.mode";
import { locationQueries } from "../location.queries";
import type { LocationRecord } from "../location.server";
import { LocationMap } from "../map/components/location-map";
import { LocationForm, type MapSlot } from "./location-form";
import { LocationSkeleton } from "./location-skeleton";

const map = ({ point, radius, readOnly, onPoint }: MapSlot) => (
    <LocationMap point={point} radius={radius} readOnly={readOnly} onPointChange={onPoint} />
);

/** One Location, for reading and for editing, in both modes. */
export function LocationPage({ place, id }: { place: Place; id: string }) {
    const read = useQuery(locationQueries.detail(place, id));
    // The record of the last answer stays: after a delete the next read is 404 while this page closes.
    if (read.data) return <LocationObjectPage place={place} record={read.data} />;
    if (!read.error) return <LocationSkeleton />;
    const missing = read.error instanceof AppError && read.error.status === 404;
    return missing ? <NotFoundPage /> : <RouteError error={read.error} />;
}

export function NewLocationPage({ place }: { place: Place }) {
    return <LocationObjectPage place={place} />;
}

function LocationObjectPage({ place, record }: { place: Place; record?: LocationRecord }) {
    const { rights } = useRights(contextOf(place));
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    if (!rights) return <LocationSkeleton />;
    return (
        <LocationForm
            place={place}
            record={record}
            rights={rights}
            map={map}
            back={
                <Button asChild variant="ghost" size="sm" className="-ml-3">
                    <Link {...locationsLink(place)}>
                        <ArrowLeft aria-hidden />
                        Kembali
                    </Link>
                </Button>
            }
            onSaved={(saved) => {
                queryClient.setQueryData(locationQueries.detail(place, saved.id).queryKey, saved);
                // Back must not return to the empty form.
                if (!record) void navigate({ ...locationLink(place, saved.id), replace: true });
            }}
            onRemoved={() => void navigate({ ...locationsLink(place), replace: true, state: { focusTitle: true } })}
        />
    );
}
