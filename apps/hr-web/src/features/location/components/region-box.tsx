import { Button } from "@hris/ui/button";
import { Field, useFieldAria } from "@hris/ui/field";
import { SearchChoice } from "@hris/ui/search-choice";
import { useQuery } from "@tanstack/react-query";
import { RotateCcw } from "lucide-react";
import { type MouseEvent, type Ref, useEffect, useRef, useState } from "react";
import type { ChosenRegion } from "../location.form";
import { LOCATION_TEXT, regionLabel, regionName } from "../location.labels";
import type { Place } from "../location.mode";
import { locationQueries } from "../location.queries";
import type { Region } from "../location.server";

const WAIT_MS = 300;
/** The shortest and the longest text that the API takes. */
const SHORTEST = 3;
const LONGEST = 64;
/** The API gives at most 20, so that many may hide more. */
const MOST_RESULTS = 20;

const valueOf = ({ district_code, village_code }: Region) => `${district_code}/${village_code ?? ""}`;

type Props = {
    place: Place;
    chosen: ChosenRegion | null;
    /** Each choice, also of the region that is chosen already: it fills the postal code and the zone again. */
    onChoose: (region: Region) => void;
    /** The message of the field `district_code`. */
    error?: string;
    inputRef?: Ref<HTMLButtonElement>;
    onBlur?: () => void;
    disabled?: boolean;
};

/** One box that searches a village or a district (BR19). It names the chosen region; the levels stand below it. */
export function RegionBox({ place, chosen, onChoose, error, inputRef, onBlur, disabled }: Props) {
    const [typed, setTyped] = useState("");
    const [q, setQ] = useState("");
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    const aria = useFieldAria({ error, required: true });
    // Each text has its own key, so a late answer of an older text lands beside this one, never in it.
    const found = useQuery(locationQueries.regions(place, q));

    const asks = typed.length >= SHORTEST;
    const results = asks && q === typed ? (found.data ?? []) : [];
    const busy = asks && (q !== typed || found.isFetching);
    const failed = asks && !busy && found.isError;
    const note = () => {
        if (!asks) return "";
        if (failed) return LOCATION_TEXT.regionFailed;
        if (busy) return LOCATION_TEXT.searching;
        if (results.length === 0) return LOCATION_TEXT.noRegion;
        return results.length >= MOST_RESULTS ? LOCATION_TEXT.moreRegions : "";
    };

    const search = (text: string) => {
        const wanted = text.trim().slice(0, LONGEST);
        clearTimeout(timer.current);
        setTyped(wanted);
        if (wanted.length < SHORTEST) setQ("");
        else timer.current = setTimeout(() => setQ(wanted), WAIT_MS);
    };
    const retry = (event: MouseEvent<HTMLButtonElement>) => {
        // The button goes away with the retry, so the focus returns to the search first (DS-A07).
        event.currentTarget.closest('[role="dialog"]')?.querySelector("input")?.focus();
        void found.refetch();
    };
    const text = note();
    // One element that stays while the list is open, so a screen reader hears each change of its text.
    const status = (
        <div>
            <p role="status" className={text ? "px-3 py-2 text-body text-muted-foreground" : "sr-only"}>
                {text}
            </p>
            {failed && (
                <Button variant="outline" size="sm" className="mx-3 mb-2" onClick={retry}>
                    <RotateCcw aria-hidden />
                    Coba Lagi
                </Button>
            )}
        </div>
    );

    return (
        <div className="flex min-w-0 flex-col gap-2">
            <Field label="Wilayah" aria={aria} error={error}>
                <SearchChoice
                    label="Wilayah"
                    searchLabel={LOCATION_TEXT.regionPlaceholder}
                    placeholder={LOCATION_TEXT.regionPlaceholder}
                    emptyText={LOCATION_TEXT.noRegion}
                    // No option is the value, so a choice of the same region reaches the form again.
                    value=""
                    valueText={chosen ? regionName(chosen) : undefined}
                    onChange={(value) => {
                        const region = results.find((one) => valueOf(one) === value);
                        if (region) onChoose(region);
                    }}
                    options={results.map((region) => ({ value: valueOf(region), label: regionLabel(region) }))}
                    onSearch={search}
                    busy={busy}
                    status={status}
                    trigger={{ ...aria, ref: inputRef, onBlur, disabled }}
                />
            </Field>
            {chosen && <RegionLevels chosen={chosen} />}
        </div>
    );
}

/** The four levels as text, also for a reader of the record. A district has no village. */
export function RegionLevels({ chosen }: { chosen: ChosenRegion }) {
    const levels = [
        [LOCATION_TEXT.village, chosen.village_name],
        [LOCATION_TEXT.district, chosen.district_name],
        [LOCATION_TEXT.regency, chosen.regency_name],
        [LOCATION_TEXT.province, chosen.province_name],
    ] as const;
    return (
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-help wrap-anywhere">
            {levels.map(
                ([term, name]) =>
                    name && (
                        <div key={term} className="contents">
                            <dt className="text-muted-foreground">{term}</dt>
                            <dd className="text-foreground">{name}</dd>
                        </div>
                    ),
            )}
        </dl>
    );
}
