import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { organizationQueries } from "../organization.queries";
import type { CompanyOption } from "../organization.server";

const WAIT_MS = 300;
const toOption = ({ id, label, hint }: CompanyOption) => ({ value: id, label, hint });

/**
 * The options of a choice of a Company. The API gives at most 20, so a text asks again, 300 ms after the last key.
 * `chosen` is a Company of the address: it stands in the list also when the first 20 leave it out.
 */
export function useCompanySearch(chosen?: CompanyOption) {
    const [q, setQ] = useState("");
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    const found = useQuery({ ...organizationQueries.companies(q), placeholderData: keepPreviousData });
    const items = found.data ?? [];
    const missing = q === "" && chosen && !items.some(({ id }) => id === chosen.id);
    return {
        options: [...(missing ? [chosen] : []), ...items].map(toOption),
        busy: found.isFetching,
        onSearch: (text: string) => {
            clearTimeout(timer.current);
            const wanted = text.trim().slice(0, 64); // the longest text that the API takes
            if (wanted === "") setQ("");
            else timer.current = setTimeout(() => setQ(wanted), WAIT_MS);
        },
    };
}
