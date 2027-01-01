import { useState, useSyncExternalStore } from "react";
import type { Folds } from "../organization.chart";

/** The folds and the search text of one chart. They are state of the page only, never of the address. */
export function useChartState() {
    const [folds, setFolds] = useState<Folds>({});
    const [text, setText] = useState("");
    return {
        folds,
        text,
        setText,
        searching: text.trim() !== "",
        setFolded: (ids: string[], folded: boolean) =>
            setFolds((before) => ({ ...before, ...Object.fromEntries(ids.map((id) => [id, folded])) })),
    };
}
export type ChartState = ReturnType<typeof useChartState>;

const WIDE = "(min-width: 48rem)"; // `md` (DS-L07)
const listen = (changed: () => void) => {
    const query = window.matchMedia(WIDE);
    query.addEventListener("change", changed);
    return () => query.removeEventListener("change", changed);
};

/** Whether the screen takes the chart. Below `md` the indented list replaces it (DS-F08). */
export const useWide = () =>
    useSyncExternalStore(
        listen,
        () => window.matchMedia(WIDE).matches,
        () => true,
    );
