import { Button } from "@hris/ui/button";
import { errorText } from "@hris/web-core/app-error";
import { keepPreviousData, type QueryKey, useQuery, type UseQueryOptions } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

const WAIT_MS = 300;
type Option = { id: string; label: string; hint?: string };

/**
 * A choice from another module (S27). The API gives at most 20, so a text asks again, 300 ms after the last key. The
 * result fits `SearchChoice` and `ComboboxField`.
 */
export function useChoiceSearch<T extends Option, K extends QueryKey>(
    read: (q: string) => UseQueryOptions<T[], Error, T[], K>,
    leaveOut: readonly string[] = [],
) {
    const [q, setQ] = useState("");
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    const found = useQuery({ ...read(q), placeholderData: keepPreviousData });
    const items = (found.data ?? []).filter(({ id }) => !leaveOut.includes(id));
    return {
        options: items.map(({ id, label, hint }) => ({ value: id, label, hint: hint || undefined })),
        busy: found.isFetching,
        onSearch: (text: string) => {
            clearTimeout(timer.current);
            const wanted = text.trim().slice(0, 64); // the longest text that the API takes
            if (wanted === "") setQ("");
            else timer.current = setTimeout(() => setQ(wanted), WAIT_MS);
        },
        /** Shown below the field (DS-M08). */
        failed: found.error ? (
            <>
                {errorText(found.error)}{" "}
                <Button variant="outline" size="xs" onClick={() => void found.refetch()}>
                    Coba Lagi
                </Button>
            </>
        ) : undefined,
    };
}
