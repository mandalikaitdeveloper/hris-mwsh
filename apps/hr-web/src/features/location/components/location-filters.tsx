import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { Select } from "@hris/ui/select";
import { FilterX, Search } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { LOCATION_KIND, LOCATION_STATUS, LOCATION_TEXT } from "../location.labels";
import { type LocationSearch, locationSearch } from "../location.schema";

type Props = {
    search: LocationSearch;
    onSearch: (next: Partial<LocationSearch>, replace?: boolean) => void;
};

const ALL = "all";
const WAIT_MS = 300;
const optionsOf = (every: string, labels: Record<string, string>) => [
    { value: ALL, label: every },
    ...Object.entries(labels).map(([value, label]) => ({ value, label })),
];
const KINDS = optionsOf(LOCATION_TEXT.allKinds, LOCATION_KIND);
const STATUSES = optionsOf(LOCATION_TEXT.allStatuses, LOCATION_STATUS);

export function LocationFilterRow({ search, onSearch }: Props) {
    const [text, setText] = useState(search.q ?? "");
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    // The address can change on its own, for example with Back. The box follows it.
    const [shown, setShown] = useState(search.q);
    if (search.q !== shown) {
        setShown(search.q);
        if (search.q !== (text.trim() || undefined)) setText(search.q ?? "");
    }
    const type = (next: string) => {
        setText(next);
        clearTimeout(timer.current);
        // A Location is no person, so the text may be in the address (FS11). It replaces the entry: no step per letter.
        timer.current = setTimeout(() => onSearch({ q: next.trim() || undefined }, true), WAIT_MS);
    };
    const reset = () => {
        clearTimeout(timer.current);
        setText("");
        onSearch({ q: undefined, kind: undefined, status: undefined });
    };
    return (
        <>
            <div className="md:flex-1">
                <FieldBox icon={Search}>
                    <Input
                        size="field"
                        aria-label={LOCATION_TEXT.search}
                        placeholder={LOCATION_TEXT.searchHint}
                        autoComplete="off"
                        maxLength={64}
                        className={fieldPadding(true)}
                        value={text}
                        onChange={(event) => type(event.target.value)}
                    />
                </FieldBox>
            </div>
            <Select
                label={LOCATION_TEXT.kind}
                value={search.kind ?? ALL}
                // "Semua" is no value of the API, so the schema turns it into none.
                onChange={(value) => onSearch({ kind: locationSearch.parse({ kind: value }).kind })}
                options={KINDS}
                className="md:w-44"
            />
            <Select
                label={LOCATION_TEXT.status}
                value={search.status ?? ALL}
                onChange={(value) => onSearch({ status: locationSearch.parse({ status: value }).status })}
                options={STATUSES}
                className="md:w-44"
            />
            {(text || search.kind || search.status) && (
                <Button variant="outline" size="sm" className="md:ml-auto" onClick={reset}>
                    <FilterX aria-hidden />
                    {LOCATION_TEXT.resetFilters}
                </Button>
            )}
        </>
    );
}
