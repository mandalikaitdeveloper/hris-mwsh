import { Button } from "@hris/ui/button";
import { errorText } from "@hris/web-core/app-error";
import { useMutation } from "@tanstack/react-query";
import { LoaderCircle, MapPin, Search } from "lucide-react";
import { type ChosenRegion, placesQuery, type Point } from "../location.form";
import { LOCATION_TEXT, PLACE_ERRORS } from "../location.labels";
import { locationCalls, type Place } from "../location.mode";
import { MAP_TEXT } from "../map/map.labels";

/** The API takes a search of at least 3 characters. */
const SHORTEST = 3;
const MOST_RESULTS = 5;

type Props = { place: Place; address: string; region: ChosenRegion | null; onPoint: (point: Point) => void };

/** The search of an address. It starts from its button only (BR12), and a result gives the point, never the address. */
export function PlaceSearch({ place, address, region, onPoint }: Props) {
    // A POST and no cache: each press asks, and the text stays out of every URL (FS11).
    const search = useMutation({ mutationFn: (q: string) => locationCalls(place).places(q) });
    const query = placesQuery(address, region);
    if (query.length < SHORTEST && !search.data && !search.isError) return null;
    const found = search.data?.slice(0, MOST_RESULTS);
    return (
        <div className="flex flex-col items-start gap-2">
            <Button
                variant="outline"
                size="sm"
                disabled={search.isPending || query.length < SHORTEST}
                onClick={() => search.mutate(query)}
            >
                {search.isPending ? (
                    <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                ) : (
                    <Search aria-hidden />
                )}
                {search.isPending ? LOCATION_TEXT.searching : LOCATION_TEXT.searchPlace}
            </Button>
            {search.isError && (
                <p role="status" className="text-help text-destructive">
                    {errorText(search.error, PLACE_ERRORS)}
                </p>
            )}
            {found?.length === 0 && (
                <p role="status" className="text-help text-muted-foreground">
                    {LOCATION_TEXT.noPlace}
                </p>
            )}
            {found && found.length > 0 && (
                <div className="flex w-full flex-col gap-1">
                    <ul className="flex flex-col rounded-md border border-border bg-card p-1">
                        {found.map(({ label, latitude, longitude }, index) => (
                            <li key={`${index}-${label}`}>
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    className="h-auto min-h-9 w-full justify-start py-2 text-left whitespace-normal"
                                    onClick={() => onPoint({ latitude, longitude })}
                                >
                                    <MapPin aria-hidden />
                                    {label}
                                </Button>
                            </li>
                        ))}
                    </ul>
                    <p className="text-help text-muted-foreground">{MAP_TEXT.credit}</p>
                </div>
            )}
        </div>
    );
}
