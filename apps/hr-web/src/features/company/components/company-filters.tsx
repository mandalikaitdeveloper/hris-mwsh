import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { Select } from "@hris/ui/select";
import { FilterX, Search } from "lucide-react";
import { useEffect, useEffectEvent, useState } from "react";
import { COMPANY_STATUS, COMPANY_TEXT } from "../company.labels";
import { type CompanySearch, companySearch } from "../company.schema";

type Props = { search: CompanySearch; onSearch: (next: Partial<CompanySearch>) => void };

const ALL = "all";
const STATUS_OPTIONS = [
    { value: ALL, label: "Semua Status" },
    ...Object.entries(COMPANY_STATUS).map(([value, label]) => ({ value, label })),
];
const WAIT_MS = 300;
const addressOf = ({ q, status, cursor }: CompanySearch) => JSON.stringify([q, status, cursor]);

/** The filters live in the URL (FD04). Only the text that the person still types lives here. */
export function CompanyFilters({ search, onSearch }: Props) {
    const q = search.q ?? "";
    const [text, setText] = useState(q);
    /** The typed text that the address does not hold yet. A new object starts the wait again. */
    const [waiting, setWaiting] = useState<{ text: string }>();
    const address = addressOf(search);
    const [seen, setSeen] = useState(address);
    const [sent, setSent] = useState(address);

    // The address changed, and not by these filters: Back in the browser, a link, or the pager. It wins (FD04).
    if (address !== seen) {
        setSeen(address);
        if (address !== sent) {
            setSent(address);
            setWaiting(undefined);
            setText(q);
        }
    }

    const write = (next: Partial<CompanySearch>) => {
        setSent(addressOf({ ...search, ...next }));
        onSearch(next);
    };
    const ask = useEffectEvent((wanted: string) => {
        setWaiting(undefined);
        write({ q: wanted || undefined, cursor: undefined });
    });
    useEffect(() => {
        if (!waiting) return;
        const timer = setTimeout(() => ask(waiting.text.trim()), WAIT_MS);
        return () => clearTimeout(timer);
    }, [waiting]);

    const type = (next: string) => {
        setText(next);
        setWaiting({ text: next });
    };
    const reset = () => {
        setText("");
        setWaiting(undefined);
        write({ q: undefined, status: undefined, cursor: undefined });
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
                    write({ status: companySearch.parse({ status: value }).status, cursor: undefined });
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
