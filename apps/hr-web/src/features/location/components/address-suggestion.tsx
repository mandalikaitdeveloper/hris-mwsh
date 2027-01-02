import { Button } from "@hris/ui/button";
import { ClipboardCheck } from "lucide-react";
import { LOCATION_TEXT, PLACE_ERRORS } from "../location.labels";
import type { PlaceAt } from "../location.server";
import { MAP_TEXT } from "../map/map.labels";
import type { Suggestion } from "./use-address-suggestion";

const FAILED = {
    abroad: LOCATION_TEXT.positionAbroad,
    busy: PLACE_ERRORS.rate_limited,
    none: LOCATION_TEXT.noSuggestion,
};

/** The parts of the address that the answer has. A district has no village. */
const partsOf = ({ address, region }: PlaceAt) =>
    [address, region?.village_name, region?.district_name, region?.regency_name].filter((part) => !!part);

type Props = {
    suggestion: Suggestion | undefined;
    onUse: (found: PlaceAt) => void;
};

/** The suggested address of a position: text first, and nothing changes before the press (BR30, AC31). */
export function AddressSuggestion({ suggestion, onUse }: Props) {
    const found = suggestion && "found" in suggestion ? suggestion.found : undefined;
    const parts = found ? partsOf(found) : [];
    const usable = found && parts.length > 0 ? found : undefined;
    const failed = suggestion && "failed" in suggestion ? FAILED[suggestion.failed] : undefined;
    const message = failed ?? (found && !usable ? LOCATION_TEXT.noSuggestion : undefined);
    const tone = usable ? "border-info/25 bg-info/10" : "border-warning/25 bg-warning/10";
    return (
        <div
            className={
                suggestion
                    ? `order-last flex basis-full flex-col items-start gap-2 rounded-md border p-3 text-help ${tone}`
                    : "sr-only"
            }
        >
            {/* The region stays in the page, so a screen reader hears each new text. */}
            <p role="status">
                {usable && <span className="block">{LOCATION_TEXT.suggestedAddress(parts.join(", "))}</span>}
                {usable && !usable.region && <span className="block">{LOCATION_TEXT.noSuggestedRegion}</span>}
                {message}
            </p>
            {usable && (
                <>
                    <Button variant="outline" size="sm" className="min-h-9" onClick={() => onUse(usable)}>
                        <ClipboardCheck aria-hidden />
                        {LOCATION_TEXT.useAddress}
                    </Button>
                    <p className="text-muted-foreground">{MAP_TEXT.credit}</p>
                </>
            )}
        </div>
    );
}
