import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { SearchChoice } from "@hris/ui/search-choice";
import { Select } from "@hris/ui/select";
import { useQuery } from "@tanstack/react-query";
import { FilterX, Search } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { organizationQueries } from "#/features/organization/organization.queries";
import { ACCESS_STATE, PEOPLE_TEXT } from "../account.labels";
import { type PeopleSearch, peopleSearch } from "../account.schema";
import { useChoiceSearch } from "./use-choice-search";

type Props = {
    inGroup: boolean;
    search: PeopleSearch;
    onSearch: (next: Partial<PeopleSearch>) => void;
    /** Hears the text after a pause. It holds names, so it never goes into the address (FS11). */
    onText: (text: string) => void;
};

const ALL = "all";
const ACCESS_OPTIONS = [
    { value: ALL, label: "Semua Status" },
    ...Object.entries(ACCESS_STATE).map(([value, label]) => ({ value, label })),
];
const WAIT_MS = 300;

export function PeopleFilters({ inGroup, search, onSearch, onText }: Props) {
    const [text, setText] = useState("");
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    const type = (next: string) => {
        setText(next);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => onText(next.trim()), WAIT_MS);
    };
    const reset = () => {
        clearTimeout(timer.current);
        setText("");
        onText("");
        onSearch({ access: undefined, company: undefined, cursor: undefined });
    };
    return (
        <div className="flex flex-col gap-4 rounded-md border border-border bg-muted/50 p-4 md:flex-row md:items-center">
            <div className="md:w-72">
                <FieldBox icon={Search}>
                    <Input
                        size="field"
                        aria-label="Cari"
                        placeholder={PEOPLE_TEXT.searchHint}
                        autoComplete="off"
                        maxLength={64}
                        className={fieldPadding(true)}
                        value={text}
                        onChange={(event) => type(event.target.value)}
                    />
                </FieldBox>
            </div>
            {inGroup && (
                <CompanyFilter
                    value={search.company}
                    onChange={(company) => onSearch({ company, cursor: undefined })}
                />
            )}
            <Select
                label="Status Akses"
                value={search.access ?? ALL}
                onChange={(value) => {
                    // "Semua Status" is no state of the API, so the schema turns it into none.
                    onSearch({ access: peopleSearch.parse({ access: value }).access, cursor: undefined });
                }}
                options={ACCESS_OPTIONS}
                className="md:w-44"
            />
            {(text || search.access || search.company) && (
                <Button variant="outline" size="sm" className="md:ml-auto" onClick={reset}>
                    <FilterX aria-hidden />
                    Hapus Filter
                </Button>
            )}
        </div>
    );
}

type CompanyProps = { value: string | undefined; onChange: (company: string | undefined) => void };

function CompanyFilter({ value, onChange }: CompanyProps) {
    const { failed: _failed, options, ...choice } = useChoiceSearch(organizationQueries.companies);
    // A Company of the address can be missing in the first 20.
    const named = useQuery({ ...organizationQueries.company(value ?? ""), enabled: value !== undefined });
    const missing = (named.data ?? []).filter(({ id }) => !options.some((option) => option.value === id));
    return (
        <SearchChoice
            {...choice}
            label="Perusahaan"
            searchLabel="Cari perusahaan"
            placeholder="Pilih perusahaan"
            emptyText="Perusahaan tidak ditemukan"
            pinned={{ value: ALL, label: "Semua Perusahaan" }}
            options={[...missing.map(({ id, label, hint }) => ({ value: id, label, hint })), ...options]}
            value={value ?? ALL}
            onChange={(next) => onChange(next === ALL ? undefined : next)}
            className="h-9 min-h-9 md:w-64"
        />
    );
}
