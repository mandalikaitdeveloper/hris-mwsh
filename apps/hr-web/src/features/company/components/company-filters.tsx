import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { Select } from "@hris/ui/select";
import { FilterX, Search } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { COMPANY_STATUS, COMPANY_TEXT } from "../company.labels";
import { type CompanySearch, companySearch } from "../company.schema";

type Props = { search: CompanySearch; onSearch: (next: Partial<CompanySearch>) => void };

const ALL = "all";
const STATUS_OPTIONS = [
    { value: ALL, label: "Semua Status" },
    ...Object.entries(COMPANY_STATUS).map(([value, label]) => ({ value, label })),
];
const WAIT_MS = 300;

/** The filters live in the URL (FD04). Only the text that the person still types lives here. */
export function CompanyFilters({ search, onSearch }: Props) {
    const q = search.q ?? "";
    const [text, setText] = useState(q);
    const [seen, setSeen] = useState(q);
    const [sent, setSent] = useState(q);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);

    // The address changed, and not by this field: Back in the browser, or a link.
    if (q !== seen) {
        setSeen(q);
        if (q !== sent) {
            setSent(q);
            setText(q);
        }
    }

    const type = (next: string) => {
        setText(next);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => {
            const wanted = next.trim();
            setSent(wanted);
            onSearch({ q: wanted || undefined, cursor: undefined });
        }, WAIT_MS);
    };
    const reset = () => {
        clearTimeout(timer.current);
        setText("");
        setSent("");
        onSearch({ q: undefined, status: undefined, cursor: undefined });
    };
    return (
        <div className="flex flex-col gap-4 rounded-md border border-border bg-muted/50 p-4 md:flex-row md:items-center">
            <div className="md:w-72">
                <FieldBox icon={Search}>
                    <Input
                        size="field"
                        aria-label="Cari"
                        placeholder={COMPANY_TEXT.searchHint}
                        autoComplete="off"
                        maxLength={64}
                        className={fieldPadding(true)}
                        value={text}
                        onChange={(event) => type(event.target.value)}
                    />
                </FieldBox>
            </div>
            <Select
                label="Status"
                value={search.status ?? ALL}
                onChange={(value) => {
                    // "Semua Status" is no status of the API, so the schema turns it into none.
                    onSearch({ status: companySearch.parse({ status: value }).status, cursor: undefined });
                }}
                options={STATUS_OPTIONS}
                className="md:w-44"
            />
            {(q || search.status) && (
                <Button variant="outline" size="sm" className="md:ml-auto" onClick={reset}>
                    <FilterX aria-hidden />
                    Hapus Filter
                </Button>
            )}
        </div>
    );
}
